package google_cloudsql

import (
	"context"
	"fmt"
	"time"

	alloydb "cloud.google.com/go/alloydb/apiv1alpha"
	"cloud.google.com/go/alloydb/apiv1alpha/alloydbpb"
	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
	"google.golang.org/api/option"
	"google.golang.org/api/sqladmin/v1beta4"
)

const resourceLookupTimeout = 30 * time.Second

// GetSystemState - Gets system information about a Cloud SQL or AlloyDB instance
func GetSystemState(ctx context.Context, server *state.Server, logger *util.Logger) (system state.SystemState) {
	config := server.Config
	system.Info.Type = state.GoogleCloudSQLSystem
	server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")

	ctx, cancel := context.WithTimeout(ctx, resourceLookupTimeout)
	defer cancel()

	var labels map[string]string
	var err error
	if config.GcpCloudSQLInstanceID != "" {
		labels, err = getCloudSQLLabels(ctx, config)
	} else if config.GcpAlloyDBClusterID != "" && config.GcpAlloyDBInstanceID != "" {
		labels, err = getAlloyDBLabels(ctx, config)
	}
	if err != nil {
		logger.PrintWarning("GCP/System: Could not get instance labels, resource tags will not be set: %s", err)
		return
	}

	system.Info.ResourceTags = labels
	return
}

func getClientOptions(config config.ServerConfig) (clientOpts []option.ClientOption) {
	if config.GcpCredentialsFile != "" {
		clientOpts = append(clientOpts, option.WithCredentialsFile(config.GcpCredentialsFile))
	}
	return
}

func getCloudSQLLabels(ctx context.Context, config config.ServerConfig) (map[string]string, error) {
	if config.GcpProjectID == "" {
		return nil, fmt.Errorf("gcp_project_id / GCP_PROJECT_ID is required")
	}
	service, err := sqladmin.NewService(ctx, getClientOptions(config)...)
	if err != nil {
		return nil, fmt.Errorf("creating Cloud SQL Admin client: %w (requires GCP credentials)", err)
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
	if config.GcpProjectID == "" || config.GcpRegion == "" {
		return nil, fmt.Errorf("gcp_project_id / GCP_PROJECT_ID and gcp_region / GCP_REGION are required")
	}
	client, err := alloydb.NewAlloyDBAdminClient(ctx, getClientOptions(config)...)
	if err != nil {
		return nil, fmt.Errorf("creating AlloyDB Admin client: %w (requires GCP credentials)", err)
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
