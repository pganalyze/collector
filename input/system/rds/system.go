package rds

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
	"github.com/pganalyze/collector/util/awsutil"
)

// Aurora storage is automatically extended up to a version-dependent maximum,
// so report that as total disk space since CloudWatch does not expose it.
// See https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html#RDS_Limits.FileSize.Aurora
const (
	auroraMaxStorage128TiB uint64 = 128 * 1024 * 1024 * 1024 * 1024
	auroraMaxStorage256TiB uint64 = 256 * 1024 * 1024 * 1024 * 1024
)

// First minor version per major that raised the limit from 128 to 256 TiB (18+ always has 256 TiB)
var auroraMinMinorFor256TiB = map[int]int{
	15: 13,
	16: 9,
	17: 5,
}

// AuroraMaxStorage returns the maximum cluster volume size in bytes for an
// Aurora PostgreSQL engine version (e.g. "16.9"), defaulting to 128 TiB.
func AuroraMaxStorage(engineVersion string) uint64 {
	parts := strings.SplitN(engineVersion, ".", 3)
	if len(parts) < 2 {
		return auroraMaxStorage128TiB
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return auroraMaxStorage128TiB
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return auroraMaxStorage128TiB
	}
	if major > 17 {
		return auroraMaxStorage256TiB
	}
	if minMinor, ok := auroraMinMinorFor256TiB[major]; ok && minor >= minMinor {
		return auroraMaxStorage256TiB
	}
	return auroraMaxStorage128TiB
}

// GetSystemState - Gets system information about an Amazon RDS instance
func GetSystemState(ctx context.Context, server *state.Server, logger *util.Logger) (system state.SystemState) {
	config := server.Config
	system.Info.Type = state.AmazonRdsSystem

	account, err := awsutil.GetAccount(ctx, config)
	if err != nil {
		server.SelfTest.MarkCollectionAspectError(state.CollectionAspectSystemStats, "error getting session: %v", err)
		logger.PrintError("Rds/System: Encountered error getting session: %v\n", err)
		system.Info.ClusterIDUnknown = true
		return
	}

	rdsSvc := account.RDS

	instance, err := awsutil.FindRdsInstance(ctx, config, account, logger)
	if err != nil {
		server.SelfTest.MarkCollectionAspectError(state.CollectionAspectSystemStats, "error finding instance: %v", err)
		logger.PrintError("Rds/System: Encountered error when looking for instance: %v\n", err)
		system.Info.ClusterIDUnknown = true
		return
	}

	clusterID := util.StringPtrToString(instance.DBClusterIdentifier)
	if clusterID != "" {
		// Combine AWS account ID, region, and cluster ID to support distinct server groups across accounts and regions in an organization
		// DBInstanceArn: arn:aws:rds:<region>:<account-id>:<resourcetype>:<name>
		arnParts := strings.Split(util.StringPtrToString(instance.DBInstanceArn), ":")
		if len(arnParts) >= 5 {
			region, accountID := arnParts[3], arnParts[4]
			if region != "" && accountID != "" {
				clusterID = accountID + "/" + region + "/" + clusterID
			}
		}
	}
	system.Info.ClusterID = clusterID

	isAurora := util.StringPtrToString(instance.Engine) == "aurora-postgresql"
	auroraMaxStorage := AuroraMaxStorage(util.StringPtrToString(instance.EngineVersion))

	isServerless := util.StringPtrToString(instance.DBInstanceClass) == "db.serverless"

	system.Info.AmazonRds = &state.SystemInfoAmazonRds{
		Region:                     config.AwsRegion,
		InstanceClass:              util.StringPtrToString(instance.DBInstanceClass),
		InstanceID:                 util.StringPtrToString(instance.DBInstanceIdentifier),
		Status:                     util.StringPtrToString(instance.DBInstanceStatus),
		AvailabilityZone:           util.StringPtrToString(instance.AvailabilityZone),
		PubliclyAccessible:         util.BoolPtrToBool(instance.PubliclyAccessible),
		MultiAz:                    util.BoolPtrToBool(instance.MultiAZ),
		SecondaryAvailabilityZone:  util.StringPtrToString(instance.SecondaryAvailabilityZone),
		CaCertificate:              util.StringPtrToString(instance.CACertificateIdentifier),
		AutoMinorVersionUpgrade:    util.BoolPtrToBool(instance.AutoMinorVersionUpgrade),
		PreferredMaintenanceWindow: util.StringPtrToString(instance.PreferredMaintenanceWindow),
		PreferredBackupWindow:      util.StringPtrToString(instance.PreferredBackupWindow),
		LatestRestorableTime:       util.TimePtrToTime(instance.LatestRestorableTime),
		BackupRetentionPeriodDays:  util.Int32PtrToInt(instance.BackupRetentionPeriod),
		MasterUsername:             util.StringPtrToString(instance.MasterUsername),
		InitialDbName:              util.StringPtrToString(instance.DBName),
		CreatedAt:                  util.TimePtrToTime(instance.InstanceCreateTime),
		PerformanceInsights:        util.BoolPtrToBool(instance.PerformanceInsightsEnabled),
		IAMAuthentication:          util.BoolPtrToBool(instance.IAMDatabaseAuthenticationEnabled),
		DeletionProtection:         util.BoolPtrToBool(instance.DeletionProtection),
		IsAuroraPostgres:           isAurora,
		IsAuroraServerless:         isServerless,
	}

	tags := make(map[string]string)
	for _, tag := range instance.TagList {
		tags[*tag.Key] = util.StringPtrToString(tag.Value)
	}

	system.Info.ResourceTags = tags

	for _, exportName := range instance.EnabledCloudwatchLogsExports {
		if exportName == "postgresql" {
			system.Info.AmazonRds.PostgresLogExport = true
		}
	}

	group := &instance.DBParameterGroups[0]

	pgssParam, err := awsutil.GetRdsParameter(ctx, group, "shared_preload_libraries", rdsSvc)
	if err != nil {
		server.SelfTest.MarkCollectionAspectError(state.CollectionAspectSystemStats, "error getting RDS parameter: %v", err)
		logger.PrintVerbose("Could not get RDS parameter: %s", err)
	}
	if pgssParam != nil && pgssParam.ParameterValue != nil {
		system.Info.AmazonRds.ParameterPgssEnabled = strings.Contains(*pgssParam.ParameterValue, "pg_stat_statements")
		system.Info.AmazonRds.ParameterAutoExplainEnabled = strings.Contains(*pgssParam.ParameterValue, "auto_explain")
	} else {
		system.Info.AmazonRds.ParameterPgssEnabled = false
		system.Info.AmazonRds.ParameterAutoExplainEnabled = false
	}
	if group.ParameterApplyStatus != nil {
		system.Info.AmazonRds.ParameterApplyStatus = *group.ParameterApplyStatus
	}

	dbInstanceID := *instance.DBInstanceIdentifier
	dbClusterID := util.StringPtrToString(instance.DBClusterIdentifier)
	cloudWatchReader := awsutil.NewRdsCloudWatchReader(account, logger, dbInstanceID, dbClusterID)

	system.Disks = make(state.DiskMap)
	system.Disks["default"] = state.Disk{
		DiskType:        util.StringPtrToString(instance.StorageType),
		ProvisionedIOPS: uint32(util.Int32PtrToInt(instance.Iops)),
		Encrypted:       util.BoolPtrToBool(instance.StorageEncrypted),
	}

	system.DiskStats = make(state.DiskStatsMap)
	system.DiskStats["default"] = state.DiskStats{
		DiffedOnInput: true,
		DiffedValues: &state.DiffedDiskStats{
			ReadOperationsPerSecond:  float64(cloudWatchReader.GetRdsIntMetric(ctx, "ReadIOPS", "Count/Second")),
			WriteOperationsPerSecond: float64(cloudWatchReader.GetRdsIntMetric(ctx, "WriteIOPS", "Count/Second")),
			BytesReadPerSecond:       float64(cloudWatchReader.GetRdsIntMetric(ctx, "ReadThroughput", "Bytes/Second")),
			BytesWrittenPerSecond:    float64(cloudWatchReader.GetRdsIntMetric(ctx, "WriteThroughput", "Bytes/Second")),
			AvgQueueSize:             int32(cloudWatchReader.GetRdsIntMetric(ctx, "DiskQueueDepth", "Count")),
			AvgReadLatency:           cloudWatchReader.GetRdsFloatMetric(ctx, "ReadLatency", "Seconds") * 1000,
			AvgWriteLatency:          cloudWatchReader.GetRdsFloatMetric(ctx, "WriteLatency", "Seconds") * 1000,
		},
	}

	system.XlogUsedBytes = uint64(cloudWatchReader.GetRdsIntMetric(ctx, "TransactionLogsDiskUsage", "Bytes"))

	if instance.EnhancedMonitoringResourceArn != nil && instance.MonitoringInterval != nil && *instance.MonitoringInterval != 0 {
		system.Info.AmazonRds.EnhancedMonitoring = true

		resp, err := account.CloudWatchLogs.GetLogEvents(ctx, &cloudwatchlogs.GetLogEventsInput{
			LogGroupName:  aws.String("RDSOSMetrics"),
			LogStreamName: instance.DbiResourceId,
			Limit:         aws.Int32(1),
		})
		if err != nil {
			server.SelfTest.MarkCollectionAspectError(state.CollectionAspectSystemStats, "error getting system state: %v", err)
			fmt.Printf("Error: %v\n", err)
			return
		}

		if len(resp.Events) > 0 {
			event := resp.Events[0]
			str := event.Message
			if str != nil {
				var osSnapshot RdsOsSnapshot
				err = json.Unmarshal([]byte(*str), &osSnapshot)
				if err != nil {
					server.SelfTest.MarkCollectionAspectError(state.CollectionAspectSystemStats, "error decoding system state: %v", err)
					fmt.Printf("Error: %v\n", err)
					return
				}

				system.CPUStats = make(state.CPUStatisticMap)
				system.CPUStats["all"] = state.CPUStatistic{
					DiffedOnInput: true,
					DiffedValues: &state.DiffedSystemCPUStats{
						GuestPercent:  float64(osSnapshot.CPUUtilization.Guest),
						IdlePercent:   float64(osSnapshot.CPUUtilization.Idle),
						IrqPercent:    float64(osSnapshot.CPUUtilization.Irq),
						IowaitPercent: float64(osSnapshot.CPUUtilization.Wait),
						SystemPercent: float64(osSnapshot.CPUUtilization.System),
						UserPercent:   float64(osSnapshot.CPUUtilization.User),
						StealPercent:  float64(osSnapshot.CPUUtilization.Steal),
						NicePercent:   float64(osSnapshot.CPUUtilization.Nice),
					},
				}

				system.CPUInfo.SocketCount = 1
				system.CPUInfo.LogicalCoreCount = int32(osSnapshot.NumVCPUs)
				system.CPUInfo.PhysicalCoreCount = int32(osSnapshot.NumVCPUs)

				system.Scheduler.Loadavg1min = float64(osSnapshot.LoadAverageMinute.One)
				system.Scheduler.Loadavg5min = float64(osSnapshot.LoadAverageMinute.Five)
				system.Scheduler.Loadavg15min = float64(osSnapshot.LoadAverageMinute.Fifteen)

				system.Memory.ActiveBytes = uint64(osSnapshot.Memory.Active * 1024)
				system.Memory.BuffersBytes = uint64(osSnapshot.Memory.Buffers * 1024)
				system.Memory.CachedBytes = uint64(osSnapshot.Memory.Cached * 1024)
				system.Memory.DirtyBytes = uint64(osSnapshot.Memory.Dirty * 1024)
				system.Memory.FreeBytes = uint64(osSnapshot.Memory.Free * 1024)
				system.Memory.HugePagesFree = uint64(osSnapshot.Memory.HugePagesFree)
				system.Memory.HugePagesReserved = uint64(osSnapshot.Memory.HugePagesRsvd)
				system.Memory.HugePagesSizeBytes = uint64(osSnapshot.Memory.HugePagesSize * 1024)
				system.Memory.HugePagesSurplus = uint64(osSnapshot.Memory.HugePagesSurp)
				system.Memory.HugePagesTotal = uint64(osSnapshot.Memory.HugePagesTotal)
				system.Memory.InactiveBytes = uint64(osSnapshot.Memory.Inactive * 1024)
				system.Memory.MappedBytes = uint64(osSnapshot.Memory.Mapped * 1024)
				system.Memory.PageTablesBytes = uint64(osSnapshot.Memory.PageTables * 1024)
				system.Memory.SlabBytes = uint64(osSnapshot.Memory.Slab * 1024)
				system.Memory.SwapTotalBytes = uint64(osSnapshot.Swap.Total) * 1024
				system.Memory.SwapUsedBytes = uint64(osSnapshot.Swap.Total-osSnapshot.Swap.Free) * 1024
				system.Memory.TotalBytes = uint64(osSnapshot.Memory.Total * 1024)
				system.Memory.WritebackBytes = uint64(osSnapshot.Memory.Writeback * 1024)

				system.NetworkStats = make(state.NetworkStatsMap)
				for _, networkIf := range osSnapshot.Network {
					// Practically this always has one entry, and oddly enough we don't have
					// the throughput numbers on a per interface basis...
					system.NetworkStats[networkIf.Interface] = state.NetworkStats{
						DiffedOnInput: true,
						DiffedValues: &state.DiffedNetworkStats{
							ReceiveThroughputBytesPerSecond:  uint64(cloudWatchReader.GetRdsIntMetric(ctx, "NetworkReceiveThroughput", "Bytes/Second")),
							TransmitThroughputBytesPerSecond: uint64(cloudWatchReader.GetRdsIntMetric(ctx, "NetworkTransmitThroughput", "Bytes/Second")),
						},
					}
				}

				for _, disk := range osSnapshot.DiskIO {
					// "The rdsdev device relates to the /rdsdbdata file system, where all database files and logs are stored"
					// Source: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_Monitoring.OS.html
					if disk.Device == "rdsdev" {
						system.DiskStats["default"].DiffedValues.UtilizationPercent = float64(disk.Util)
					}
				}

				system.DataDirectoryPartition = "/rdsdbdata"
				system.DiskPartitions = make(state.DiskPartitionMap)

				var auroraVolumeUsed int64
				if isAurora {
					auroraVolumeUsed = cloudWatchReader.GetRdsClusterIntMetric(ctx, "VolumeBytesUsed", "Bytes")
				}
				for _, diskPartition := range osSnapshot.FileSystems {
					dp := state.DiskPartition{
						DiskName:      "default",
						PartitionName: diskPartition.Name,
						UsedBytes:     uint64(diskPartition.Used * 1024),
						TotalBytes:    uint64(diskPartition.Total * 1024),
					}
					if isAurora && diskPartition.MountPoint == system.DataDirectoryPartition {
						dp.UsedBytes = uint64(auroraVolumeUsed)
						dp.TotalBytes = auroraMaxStorage
					}
					system.DiskPartitions[diskPartition.MountPoint] = dp
				}
			}
		}
	} else {
		system.CPUStats = make(state.CPUStatisticMap)
		system.CPUStats["all"] = state.CPUStatistic{
			DiffedOnInput: true,
			DiffedValues: &state.DiffedSystemCPUStats{
				UserPercent: cloudWatchReader.GetRdsFloatMetric(ctx, "CPUUtilization", "Percent"),
			},
		}

		system.NetworkStats = make(state.NetworkStatsMap)
		system.NetworkStats["default"] = state.NetworkStats{
			DiffedOnInput: true,
			DiffedValues: &state.DiffedNetworkStats{
				ReceiveThroughputBytesPerSecond:  uint64(cloudWatchReader.GetRdsIntMetric(ctx, "NetworkReceiveThroughput", "Bytes/Second")),
				TransmitThroughputBytesPerSecond: uint64(cloudWatchReader.GetRdsIntMetric(ctx, "NetworkTransmitThroughput", "Bytes/Second")),
			},
		}

		system.Memory.FreeBytes = uint64(cloudWatchReader.GetRdsIntMetric(ctx, "FreeableMemory", "Bytes"))
		system.Memory.SwapUsedBytes = uint64(cloudWatchReader.GetRdsIntMetric(ctx, "SwapUsage", "Bytes"))

		if isAurora {
			auroraVolumeUsed := cloudWatchReader.GetRdsClusterIntMetric(ctx, "VolumeBytesUsed", "Bytes")
			system.DiskPartitions = make(state.DiskPartitionMap)
			system.DiskPartitions["/"] = state.DiskPartition{
				DiskName:   "default",
				UsedBytes:  uint64(auroraVolumeUsed),
				TotalBytes: auroraMaxStorage,
			}
		} else if instance.AllocatedStorage != nil {
			bytesTotal := int64(util.Int32PtrToInt(instance.AllocatedStorage)) * 1024 * 1024 * 1024
			bytesFree := cloudWatchReader.GetRdsIntMetric(ctx, "FreeStorageSpace", "Bytes")
			system.DiskPartitions = make(state.DiskPartitionMap)
			system.DiskPartitions["/"] = state.DiskPartition{
				DiskName:   "default",
				UsedBytes:  uint64(bytesTotal - bytesFree),
				TotalBytes: uint64(bytesTotal),
			}
		}
	}

	server.SelfTest.MarkCollectionAspectOk(state.CollectionAspectSystemStats)

	return
}
