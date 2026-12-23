package google_cloudsql

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	alloydb "cloud.google.com/go/alloydb/apiv1alpha"
	"cloud.google.com/go/alloydb/apiv1alpha/alloydbpb"
	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/option"
	"google.golang.org/api/sqladmin/v1beta4"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const resourceLookupTimeout = 30 * time.Second

var errNoCredentials = errors.New("no Google Cloud credentials found")

// GetSystemState - Gets system information about a Cloud SQL or AlloyDB instance
func GetSystemState(ctx context.Context, server *state.Server, logger *util.Logger, opts state.CollectionOpts) (system state.SystemState) {
	config := server.Config
	system.Info.Type = state.GoogleCloudSQLSystem
	server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")

	if !hasInstanceIdentifiers(config) {
		return
	}

	// Labels only change when a lookup succeeds, otherwise keep the previous ones
	system.Info.ResourceTags = server.PrevState.System.Info.ResourceTags
	if server.GcpInstanceInfo.AuthFailed && !opts.TestRun {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, resourceLookupTimeout)
	defer cancel()

	labels, err := getInstanceLabels(ctx, config)
	if err != nil {
		handleLookupError(server, logger, err)
		return
	}

	server.GcpInstanceInfo.AuthFailed = false
	system.Info.ResourceTags = labels
	return
}

func hasInstanceIdentifiers(config config.ServerConfig) bool {
	if config.GcpCloudSQLInstanceID != "" {
		return config.GcpProjectID != ""
	}
	return config.GcpProjectID != "" && config.GcpRegion != "" && config.GcpAlloyDBClusterID != "" && config.GcpAlloyDBInstanceID != ""
}

func getInstanceLabels(ctx context.Context, config config.ServerConfig) (map[string]string, error) {
	clientOpts, err := getClientOptions(config)
	if err != nil {
		return nil, err
	}
	if config.GcpCloudSQLInstanceID != "" {
		return getCloudSQLLabels(ctx, config, clientOpts)
	}
	return getAlloyDBLabels(ctx, config, clientOpts)
}

func getCloudSQLLabels(ctx context.Context, config config.ServerConfig, clientOpts []option.ClientOption) (map[string]string, error) {
	service, err := sqladmin.NewService(ctx, clientOpts...)
	if err != nil {
		return nil, newClientError(clientOpts, "Cloud SQL Admin", err)
	}
	instance, err := service.Instances.Get(config.GcpProjectID, config.GcpCloudSQLInstanceID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("getting Cloud SQL instance (requires cloudsql.instances.get permission): %w", err)
	}
	if instance.Settings == nil {
		return nil, nil
	}
	return instance.Settings.UserLabels, nil
}

func getAlloyDBLabels(ctx context.Context, config config.ServerConfig, clientOpts []option.ClientOption) (map[string]string, error) {
	client, err := alloydb.NewAlloyDBAdminClient(ctx, clientOpts...)
	if err != nil {
		return nil, newClientError(clientOpts, "AlloyDB Admin", err)
	}
	defer client.Close()

	instance, err := client.GetInstance(ctx, &alloydbpb.GetInstanceRequest{
		Name: fmt.Sprintf("projects/%s/locations/%s/clusters/%s/instances/%s", config.GcpProjectID, config.GcpRegion, config.GcpAlloyDBClusterID, config.GcpAlloyDBInstanceID),
	})
	if err != nil {
		return nil, fmt.Errorf("getting AlloyDB instance (requires alloydb.instances.get permission): %w", err)
	}
	return instance.Labels, nil
}

// IAM authentication connects using the application default credentials, so
// use the same identity here instead of gcp_credentials_file
func getClientOptions(config config.ServerConfig) ([]option.ClientOption, error) {
	if config.GcpCredentialsFile == "" || config.DbUseIamAuth {
		return nil, nil
	}
	credentialsOpt, err := credentialsFileOption(config.GcpCredentialsFile)
	if err != nil {
		return nil, err
	}
	return []option.ClientOption{credentialsOpt}, nil
}

// Without a credentials file the client uses the application default
// credentials, and failing to create it means none were found
func newClientError(clientOpts []option.ClientOption, what string, err error) error {
	if len(clientOpts) == 0 {
		return fmt.Errorf("%w (creating %s client: %s)", errNoCredentials, what, err)
	}
	return fmt.Errorf("creating %s client: %s", what, err)
}

func handleLookupError(server *state.Server, logger *util.Logger, err error) {
	server.SelfTest.HintCollectionAspect(state.CollectionAspectSystemStats, "Unable to get instance labels for resource tags: %s", err)

	if !errors.Is(err, errNoCredentials) && !isPermissionDenied(err) {
		logger.PrintError("GCP/System: Could not get instance labels for resource tags: %s", err)
		return
	}

	server.GcpInstanceInfo.AuthFailed = true
	logger.PrintWarning("GCP/System: Not collecting instance labels as resource tags: %s (not trying again until the collector is restarted or reloaded)", err)
}

func isPermissionDenied(err error) bool {
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code == http.StatusForbidden || apiErr.Code == http.StatusUnauthorized
	}
	code := status.Code(err)
	return code == codes.PermissionDenied || code == codes.Unauthenticated
}
