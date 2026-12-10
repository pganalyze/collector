package rds

import (
	"context"
	"fmt"

	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/util"
	"github.com/pganalyze/collector/util/awsutil"
)

// DiscoverClusterMembers returns the instances of an Aurora or Multi-AZ DB
// cluster that can be monitored. With aws_db_cluster_readonly set, the writer
// is left out. A member whose instance can't be looked up is returned with
// LookupError set, unless that is the case for all of them.
func DiscoverClusterMembers(ctx context.Context, cfg config.ServerConfig, logger *util.Logger) ([]config.ClusterMember, error) {
	account, err := awsutil.GetAccount(ctx, cfg)
	if err != nil {
		return nil, err
	}
	cluster, err := account.GetRdsCluster(ctx, cfg.AwsDbClusterID, logger)
	if err != nil {
		return nil, err
	}
	return clusterMembers(cluster, cfg.AwsDbClusterReadonly, logger, func(instanceID string) (*rdstypes.DBInstance, error) {
		return account.GetRdsInstance(ctx, instanceID, logger)
	})
}

func clusterMembers(cluster *rdstypes.DBCluster, readersOnly bool, logger *util.Logger, getInstance func(instanceID string) (*rdstypes.DBInstance, error)) ([]config.ClusterMember, error) {
	var members []config.ClusterMember
	var firstLookupErr error
	lookupsSucceeded := 0
	for _, clusterMember := range cluster.DBClusterMembers {
		instanceID := util.StringPtrToString(clusterMember.DBInstanceIdentifier)
		isWriter := clusterMember.IsClusterWriter != nil && *clusterMember.IsClusterWriter
		if instanceID == "" || (readersOnly && isWriter) {
			continue
		}

		instance, err := getInstance(instanceID)
		if err != nil {
			// The lists of clusters and instances are cached separately, so a
			// member that was just added can be missing from the instance list
			if firstLookupErr == nil {
				firstLookupErr = err
			}
			members = append(members, config.ClusterMember{ID: instanceID, Writer: isWriter, LookupError: err})
			continue
		}
		lookupsSucceeded++

		// Instances that are being created or deleted can't be connected to
		status := util.StringPtrToString(instance.DBInstanceStatus)
		if status == "creating" || status == "deleting" {
			continue
		}
		// AWS only documents a missing endpoint for instances that are being
		// created. This covers any other case, like an instance whose creation
		// failed.
		if instance.Endpoint == nil || instance.Endpoint.Address == nil {
			logger.PrintVerbose("Skipping cluster member %s, since it has no endpoint (status: %s)", instanceID, status)
			continue
		}

		member := config.ClusterMember{ID: instanceID, Host: *instance.Endpoint.Address, Writer: isWriter}
		if instance.Endpoint.Port != nil {
			member.Port = int(*instance.Endpoint.Port)
		}
		members = append(members, member)
	}
	if firstLookupErr != nil && lookupsSucceeded == 0 {
		return nil, fmt.Errorf("could not look up any cluster member: %w", firstLookupErr)
	}
	return members, nil
}
