package google_cloudsql

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
	"google.golang.org/api/googleapi"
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

func TestGetCredentialsFile(t *testing.T) {
	file := config.ServerConfig{GcpCredentialsFile: "/key.json"}
	if actual := getCredentialsFile(file); actual != "/key.json" {
		t.Errorf("expected credentials file, got %q", actual)
	}
	file.DbUseIamAuth = true
	if actual := getCredentialsFile(file); actual != "" {
		t.Errorf("expected application default credentials with IAM auth, got %q", actual)
	}
}

func newTestServer() *state.Server {
	return &state.Server{SelfTest: state.MakeSelfTest()}
}

func TestHandleLookupError(t *testing.T) {
	logger := &util.Logger{Destination: log.New(io.Discard, "", 0)}

	server := newTestServer()
	handleLookupError(server, logger, fmt.Errorf("getting instance: %w", &googleapi.Error{Code: 403}), false)
	if server.GcpInstanceInfo.RetryAfter.Before(time.Now().Add(instanceInfoRetryInterval - time.Minute)) {
		t.Errorf("expected permission error to back off, got retry after %s", server.GcpInstanceInfo.RetryAfter)
	}
	if !server.GcpInstanceInfo.Warned {
		t.Errorf("expected permission error to be marked as warned")
	}

	server = newTestServer()
	handleLookupError(server, logger, fmt.Errorf("%w (creating client)", errNoCredentials), false)
	if server.GcpInstanceInfo.RetryAfter.IsZero() || !server.GcpInstanceInfo.Warned {
		t.Errorf("expected missing credentials to back off and be marked as warned")
	}

	server = newTestServer()
	handleLookupError(server, logger, errors.New("connection reset"), false)
	if !server.GcpInstanceInfo.RetryAfter.IsZero() || server.GcpInstanceInfo.Warned {
		t.Errorf("expected other errors to retry on the next snapshot, got %+v", server.GcpInstanceInfo)
	}
}

func TestHandleLookupErrorWarnsOnce(t *testing.T) {
	var output bytes.Buffer
	logger := &util.Logger{Destination: log.New(&output, "", 0)}
	server := newTestServer()
	denied := fmt.Errorf("getting instance: %w", &googleapi.Error{Code: 403})

	if instanceInfoRetryInterval != time.Hour {
		t.Errorf("retry messages say \"every hour\", update them if the interval changes")
	}
	handleLookupError(server, logger, denied, false)
	handleLookupError(server, logger, denied, false)
	if !strings.Contains(output.String(), "will retry every hour") {
		t.Errorf("expected retry interval in warning, got: %s", output.String())
	}
	if count := strings.Count(output.String(), "W GCP/System"); count != 1 {
		t.Errorf("expected one warning for repeated permission errors, got %d: %s", count, output.String())
	}

	handleLookupError(server, logger, denied, true)
	if count := strings.Count(output.String(), "W GCP/System"); count != 2 {
		t.Errorf("expected another warning during a test run, got %d: %s", count, output.String())
	}
}

func TestGetSystemStateKeepsPreviousTagsDuringBackoff(t *testing.T) {
	logger := &util.Logger{Destination: log.New(io.Discard, "", 0)}
	server := newTestServer()
	server.Config = config.ServerConfig{GcpProjectID: "p", GcpCloudSQLInstanceID: "i"}
	server.PrevState.System.Info.ResourceTags = map[string]string{"env": "prod"}
	server.GcpInstanceInfo.RetryAfter = time.Now().Add(time.Hour)

	system := GetSystemState(context.Background(), server, logger, state.CollectionOpts{})
	if system.Info.ResourceTags["env"] != "prod" {
		t.Errorf("expected previous tags to be kept during backoff, got %v", system.Info.ResourceTags)
	}
}
