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

// How long to wait before looking up instance info again after it failed due
// to missing credentials or permissions
const instanceInfoRetryInterval = 1 * time.Hour

var errNoCredentials = errors.New("no Google Cloud credentials found")

// GetSystemState - Gets system information about a Cloud SQL or AlloyDB instance
func GetSystemState(ctx context.Context, server *state.Server, logger *util.Logger, opts state.CollectionOpts) (system state.SystemState) {
	config := server.Config
	info := &server.GcpInstanceInfo
	system.Info.Type = state.GoogleCloudSQLSystem
	server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")

	if !hasInstanceIdentifiers(config) {
		return
	}

	// Labels only change when a lookup succeeds, otherwise keep the previous ones
	system.Info.ResourceTags = server.PrevState.System.Info.ResourceTags
	if !opts.TestRun && time.Now().Before(info.RetryAfter) {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, resourceLookupTimeout)
	defer cancel()

	labels, err := getInstanceLabels(ctx, config)
	if err != nil {
		handleLookupError(server, logger, err, opts.TestRun)
		return
	}

	if info.Warned {
		logger.PrintInfo("GCP/System: Now collecting instance labels as resource tags")
	}
	info.RetryAfter = time.Time{}
	info.Warned = false
	system.Info.ResourceTags = labels
	return
}

func hasInstanceIdentifiers(config config.ServerConfig) bool {
	if config.GcpCloudSQLInstanceID != "" {
		return config.GcpProjectID != ""
	}
	return config.GcpProjectID != "" && config.GcpRegion != "" && config.GcpAlloyDBClusterID != "" && config.GcpAlloyDBInstanceID != ""
}

func handleLookupError(server *state.Server, logger *util.Logger, err error, testRun bool) {
	info := &server.GcpInstanceInfo
	server.SelfTest.HintCollectionAspect(state.CollectionAspectSystemStats, "Unable to get instance labels for resource tags: %s", err)

	noCredentials := errors.Is(err, errNoCredentials)
	if !noCredentials && !isPermissionDenied(err) {
		logger.PrintError("GCP/System: Could not get instance labels for resource tags: %s", err)
		return
	}

	info.RetryAfter = time.Now().Add(instanceInfoRetryInterval)
	if !info.Warned || testRun {
		message := fmt.Sprintf("GCP/System: Not collecting instance labels as resource tags: %s (will retry every hour)", err)
		if noCredentials {
			logger.PrintInfo("%s", message)
		} else {
			logger.PrintWarning("%s", message)
		}
	}
	info.Warned = true
}

func isPermissionDenied(err error) bool {
	var apiErr *googleapi.Error
	if errors.As(err, &apiErr) {
		return apiErr.Code == http.StatusForbidden || apiErr.Code == http.StatusUnauthorized
	}
	code := status.Code(err)
	return code == codes.PermissionDenied || code == codes.Unauthenticated
}

// IAM authentication connects using the application default credentials, so
// use the same identity here instead of the credentials file for Pub/Sub
func getCredentialsFile(config config.ServerConfig) string {
	if config.DbUseIamAuth {
		return ""
	}
	return config.GcpCredentialsFile
}

func getClientOptions(config config.ServerConfig) (clientOpts []option.ClientOption, err error) {
	if credentialsFile := getCredentialsFile(config); credentialsFile != "" {
		var credentialsOpt option.ClientOption
		credentialsOpt, err = credentialsFileOption(credentialsFile)
		if err != nil {
			return
		}
		clientOpts = append(clientOpts, credentialsOpt)
	}
	return
}

func newClientError(config config.ServerConfig, what string, err error) error {
	if getCredentialsFile(config) == "" {
		return fmt.Errorf("%w (creating %s client: %s)", errNoCredentials, what, err)
	}
	return fmt.Errorf("creating %s client: %s", what, err)
}

func getInstanceLabels(ctx context.Context, config config.ServerConfig) (map[string]string, error) {
	if config.GcpCloudSQLInstanceID != "" {
		return getCloudSQLLabels(ctx, config)
	}
	return getAlloyDBLabels(ctx, config)
}

func getCloudSQLLabels(ctx context.Context, config config.ServerConfig) (map[string]string, error) {
	clientOpts, err := getClientOptions(config)
	if err != nil {
		return nil, err
	}
	service, err := sqladmin.NewService(ctx, clientOpts...)
	if err != nil {
		return nil, newClientError(config, "Cloud SQL Admin", err)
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

func getAlloyDBLabels(ctx context.Context, config config.ServerConfig) (map[string]string, error) {
	clientOpts, err := getClientOptions(config)
	if err != nil {
		return nil, err
	}
	client, err := alloydb.NewAlloyDBAdminClient(ctx, clientOpts...)
	if err != nil {
		return nil, newClientError(config, "AlloyDB Admin", err)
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
