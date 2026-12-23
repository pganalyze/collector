package google_cloudsql

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestIsPermissionDenied(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"HTTP 403", &googleapi.Error{Code: 403}, true},
		{"wrapped HTTP 403", fmt.Errorf("getting instance: %w", &googleapi.Error{Code: 403}), true},
		{"HTTP 401", &googleapi.Error{Code: 401}, true},
		{"HTTP 404", &googleapi.Error{Code: 404}, false},
		{"gRPC permission denied", status.Error(codes.PermissionDenied, "denied"), true},
		{"gRPC not found", status.Error(codes.NotFound, "missing"), false},
		{"other error", errors.New("connection reset"), false},
	}
	for _, test := range tests {
		if actual := isPermissionDenied(test.err); actual != test.expected {
			t.Errorf("%s: expected %v, got %v", test.name, test.expected, actual)
		}
	}
}

func TestHasInstanceIdentifiers(t *testing.T) {
	tests := []struct {
		name     string
		config   config.ServerConfig
		expected bool
	}{
		{"nothing configured", config.ServerConfig{}, false},
		{"Cloud SQL", config.ServerConfig{GcpProjectID: "p", GcpCloudSQLInstanceID: "i"}, true},
		{"Cloud SQL without project", config.ServerConfig{GcpCloudSQLInstanceID: "i"}, false},
		{"AlloyDB", config.ServerConfig{GcpProjectID: "p", GcpRegion: "r", GcpAlloyDBClusterID: "c", GcpAlloyDBInstanceID: "i"}, true},
		{"AlloyDB without region", config.ServerConfig{GcpProjectID: "p", GcpAlloyDBClusterID: "c", GcpAlloyDBInstanceID: "i"}, false},
	}
	for _, test := range tests {
		if actual := hasInstanceIdentifiers(test.config); actual != test.expected {
			t.Errorf("%s: expected %v, got %v", test.name, test.expected, actual)
		}
	}
}

func TestGetClientOptions(t *testing.T) {
	credentialsFile := filepath.Join(t.TempDir(), "credentials.json")
	if err := os.WriteFile(credentialsFile, []byte(`{"type": "service_account"}`), 0600); err != nil {
		t.Fatal(err)
	}
	badFile := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badFile, []byte(`{"type": "something_else"}`), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		config      config.ServerConfig
		expectOpts  int
		expectError bool
	}{
		{"no credentials file", config.ServerConfig{}, 0, false},
		{"credentials file", config.ServerConfig{GcpCredentialsFile: credentialsFile}, 1, false},
		{"credentials file with IAM auth", config.ServerConfig{GcpCredentialsFile: credentialsFile, DbUseIamAuth: true}, 0, false},
		{"unsupported credentials file", config.ServerConfig{GcpCredentialsFile: badFile}, 0, true},
	}
	for _, test := range tests {
		opts, err := getClientOptions(test.config)
		if (err != nil) != test.expectError || len(opts) != test.expectOpts {
			t.Errorf("%s: expected %d options and error %v, got %d options and %v", test.name, test.expectOpts, test.expectError, len(opts), err)
		}
	}
}

func TestNewClientError(t *testing.T) {
	err := newClientError(nil, "Cloud SQL Admin", errors.New("could not find default credentials"))
	if !errors.Is(err, errNoCredentials) {
		t.Errorf("expected missing credentials without a credentials file, got: %s", err)
	}
	err = newClientError([]option.ClientOption{option.WithAPIKey("key")}, "Cloud SQL Admin", errors.New("invalid file"))
	if errors.Is(err, errNoCredentials) {
		t.Errorf("expected a regular error with a credentials file, got: %s", err)
	}
}

func newTestServer() *state.Server {
	return &state.Server{SelfTest: state.MakeSelfTest()}
}

func TestHandleLookupError(t *testing.T) {
	var output bytes.Buffer
	logger := &util.Logger{Destination: log.New(&output, "", 0)}

	server := newTestServer()
	handleLookupError(server, logger, fmt.Errorf("getting instance: %w", &googleapi.Error{Code: 403}))
	if !server.GcpInstanceInfo.AuthFailed {
		t.Errorf("expected permission error to disable the lookup")
	}
	if !strings.Contains(output.String(), "W GCP/System") || !strings.Contains(output.String(), "restarted or reloaded") {
		t.Errorf("expected a warning about restarting, got: %s", output.String())
	}

	output.Reset()
	server = newTestServer()
	handleLookupError(server, logger, fmt.Errorf("%w (creating client)", errNoCredentials))
	if !server.GcpInstanceInfo.AuthFailed {
		t.Errorf("expected missing credentials to disable the lookup")
	}
	if !strings.Contains(output.String(), "W GCP/System") {
		t.Errorf("expected a warning, got: %s", output.String())
	}

	output.Reset()
	server = newTestServer()
	handleLookupError(server, logger, errors.New("connection reset"))
	if server.GcpInstanceInfo.AuthFailed {
		t.Errorf("expected other errors to keep retrying on every snapshot")
	}
	if !strings.Contains(output.String(), "E GCP/System") {
		t.Errorf("expected an error message, got: %s", output.String())
	}
}

func TestGetSystemStateKeepsPreviousTagsWhenAuthFailed(t *testing.T) {
	logger := &util.Logger{Destination: log.New(io.Discard, "", 0)}
	server := newTestServer()
	server.Config = config.ServerConfig{GcpProjectID: "p", GcpCloudSQLInstanceID: "i"}
	server.PrevState.System.Info.ResourceTags = map[string]string{"env": "prod"}
	server.GcpInstanceInfo.AuthFailed = true

	system := GetSystemState(context.Background(), server, logger, state.CollectionOpts{})
	if system.Info.ResourceTags["env"] != "prod" {
		t.Errorf("expected previous tags to be kept when the lookup is disabled, got %v", system.Info.ResourceTags)
	}
}
