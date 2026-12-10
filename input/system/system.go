package system

import (
	"context"
	"fmt"

	"github.com/pganalyze/collector/config"

	"github.com/pganalyze/collector/input/system/azure"
	"github.com/pganalyze/collector/input/system/planetscale"
	"github.com/pganalyze/collector/input/system/tembo"

	"github.com/pganalyze/collector/input/postgres"
	"github.com/pganalyze/collector/input/system/crunchy_bridge"
	"github.com/pganalyze/collector/input/system/rds"
	"github.com/pganalyze/collector/input/system/selfhosted"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

// DownloadLogFiles - Downloads all new log files for the remote system and returns them
func DownloadLogFiles(ctx context.Context, server *state.Server, opts state.CollectionOpts, logger *util.Logger) (psl state.PersistedLogState, files []state.LogFile, querySamples []state.PostgresQuerySample, err error) {
	if server.Config.SystemType == "amazon_rds" {
		psl, files, querySamples, err = rds.DownloadLogFiles(ctx, server, opts, logger)
		if err != nil {
			return
		}
	} else if server.Config.SupportsPlanetScaleLogs() {
		psl, files, querySamples, err = planetscale.DownloadLogFiles(ctx, server, opts, logger)
		if err != nil {
			return
		}
	} else if server.Config.LogPgReadFile {
		psl, files, querySamples, err = postgres.LogPgReadFile(ctx, server, opts, logger)
		if err != nil {
			return
		}
	} else {
		psl = server.LogPrevState
	}

	return
}

// DiscoverClusterMembers returns the current members of a cluster. An error
// means the members could not be determined, not that there are none.
func DiscoverClusterMembers(ctx context.Context, cluster config.ClusterConfig, logger *util.Logger) ([]config.ClusterMember, error) {
	if cluster.SystemType == "amazon_rds" {
		return rds.DiscoverClusterMembers(ctx, cluster.Template, logger)
	}
	return nil, fmt.Errorf("discovering cluster members is not supported for system type \"%s\"", cluster.SystemType)
}

// GetSystemState - Retrieves a system snapshot for this system and returns it
func GetSystemState(ctx context.Context, server *state.Server, logger *util.Logger, opts state.CollectionOpts) (system state.SystemState) {
	config := server.Config
	dbHost := config.GetDbHost()
	if config.SystemType == "amazon_rds" {
		system = rds.GetSystemState(ctx, server, logger)
	} else if config.SystemType == "google_cloudsql" {
		system.Info.Type = state.GoogleCloudSQLSystem
		server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")
	} else if config.SystemType == "azure_database" {
		system = azure.GetSystemState(ctx, server, logger)
	} else if config.SystemType == "heroku" {
		system.Info.Type = state.HerokuSystem
		server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")
	} else if config.SystemType == "crunchy_bridge" {
		system = crunchy_bridge.GetSystemState(ctx, server, logger)
	} else if config.SystemType == "aiven" {
		system.Info.Type = state.AivenSystem
		server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")
	} else if config.SystemType == "tembo" {
		system = tembo.GetSystemState(ctx, server, logger)
	} else if config.SystemType == "planetscale" {
		system = planetscale.GetSystemState(ctx, server, logger)
	} else if config.SystemType == "neon" {
		system.Info.Type = state.NeonSystem
		server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")
	} else if config.SystemType == "supabase" {
		system.Info.Type = state.SupabaseSystem
		server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "not available on this platform")
	} else if dbHost == "" || dbHost == "localhost" || dbHost == "127.0.0.1" || config.AlwaysCollectSystemData {
		system = selfhosted.GetSystemState(server, logger, false)
	} else {
		if opts.TestRun {
			// Detected as self hosted, but not collecting system state as we
			// didn't detect the collector is running on the same instance as
			// the database server.
			// Leave logs for if this is a test run.
			server.SelfTest.MarkCollectionAspectNotAvailable(state.CollectionAspectSystemStats, "remote host (%s) was specified for the database address", dbHost)
			server.SelfTest.HintCollectionAspect(state.CollectionAspectSystemStats, "Consider enabling always_collect_system_data if the database is running on the same system as the collector")
			logger.PrintInfo("Skipping collection of system state: remote host (%s) was specified for the database address. Consider enabling always_collect_system_data if the database is running on the same system as the collector", dbHost)
		}
	}

	system.Info.SystemID = config.SystemID
	system.Info.SystemScope = config.SystemScope
	if config.ClusterID != "" {
		system.Info.ClusterID = config.ClusterID
		system.Info.ClusterIDUnknown = false
	}

	return
}
