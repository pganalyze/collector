package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/pkg/errors"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/input/postgres"
	"github.com/pganalyze/collector/input/system"
	"github.com/pganalyze/collector/input/system/selfhosted"
	"github.com/pganalyze/collector/logs"
	"github.com/pganalyze/collector/scheduler"
	"github.com/pganalyze/collector/selftest"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

func Run(ctx context.Context, wg *sync.WaitGroup, opts state.CollectionOpts, logger *util.Logger, configFilename string) (keepRunning bool, testRunSuccess chan bool, writeStateFile func(), shutdown func()) {
	var servers []*state.Server
	var clusters []*cluster

	keepRunning = false
	writeStateFile = func() {}
	shutdown = func() {}
	var driverCleanups []func() error

	scheduler, err := scheduler.GetScheduler()
	if err != nil {
		logger.PrintError("Error: Could not get scheduler groups")
		return
	}

	conf, err := config.Read(opts.TestRun, logger, configFilename)
	if err != nil {
		logger.PrintError("Config Error: %s", err)
		keepRunning = !opts.TestRun && !opts.DiscoverLogLocation
		if opts.TestRun {
			testRunSuccess = make(chan bool, 1)
			testRunSuccess <- false
		}
		return
	}

	needsIAMCloudSQL := false
	needsIAMAlloyDB := false
	for idx, cfg := range conf.Servers {
		conf.Servers[idx] = initServerConfig(ctx, cfg, logger)
		if cfg.DbUseIamAuth && cfg.SystemType == "google_cloudsql" {
			if cfg.GcpCloudSQLInstanceID != "" {
				needsIAMCloudSQL = true
			}
			if cfg.GcpAlloyDBClusterID != "" {
				needsIAMAlloyDB = true
			}
		}
	}

	if needsIAMCloudSQL {
		cleanups, err := postgres.RegisterCloudSQLDrivers()
		driverCleanups = append(driverCleanups, cleanups...)
		if err != nil {
			logger.PrintError("Failed to register Cloud SQL IAM drivers: %s", err)
			return
		}
	}
	if needsIAMAlloyDB {
		cleanups, err := postgres.RegisterAlloyDBDrivers()
		driverCleanups = append(driverCleanups, cleanups...)
		if err != nil {
			logger.PrintError("Failed to register AlloyDB IAM drivers: %s", err)
			return
		}
	}

	shutdown = func() {
		for _, cfg := range conf.Servers {
			shutdownServerConfig(ctx, cfg, logger)
		}
		for _, c := range clusters {
			c.shutdown(logger)
		}
		for _, cleanup := range driverCleanups {
			cleanup()
		}
	}

	// Avoid even running the scheduler when we already know its not needed
	hasAnyLogsEnabled := false
	hasAnyActivityEnabled := false
	hasAnyGoogleCloudSQL := false
	hasAnyAzureDatabase := false
	hasAnyHeroku := false
	hasAnyTembo := false

	trackFeatures := func(config config.ServerConfig, systemType string) {
		if !config.DisableLogs {
			hasAnyLogsEnabled = true
		}
		if !config.DisableActivity {
			hasAnyActivityEnabled = true
		}
		if systemType == "azure_database" {
			hasAnyAzureDatabase = true
		}
		if systemType == "google_cloudsql" {
			hasAnyGoogleCloudSQL = true
		}
		if systemType == "heroku" {
			hasAnyHeroku = true
		}
		if systemType == "tembo" {
			hasAnyTembo = true
		}
	}

	serverConfigs := conf.Servers
	for _, config := range serverConfigs {
		if opts.TestRun && opts.TestSection != "" && opts.TestSection != config.SectionName {
			continue
		}
		if !opts.CollectLogs {
			config.DisableLogs = true
		}
		servers = append(servers, state.MakeServer(config, opts.TestRun))
		trackFeatures(config, config.SystemType)
	}

	var clusterTemplates []config.ServerConfig
	for _, clusterConfig := range conf.Clusters {
		if opts.TestRun && opts.TestSection != "" && opts.TestSection != clusterConfig.SectionName {
			continue
		}
		if !opts.CollectLogs {
			clusterConfig.Template.DisableLogs = true
		}
		prefixedLogger := logger.WithPrefix(clusterConfig.SectionName)
		clusterConfig.Template.HTTPClient = config.CreateHTTPClient(clusterConfig.Template, prefixedLogger, false)
		clusters = append(clusters, &cluster{
			config:   clusterConfig,
			runCtx:   ctx,
			discover: system.DiscoverClusterMembers,
			checkStatus: func(ctx context.Context, server *state.Server) {
				memberLogger := logger.WithPrefix(server.Config.SectionName)
				if err := checkOneInitialCollectionStatus(ctx, server, opts, memberLogger); err != nil {
					memberLogger.PrintVerbose("could not check initial collection status: %s", err)
				}
			},
			start: func(ctx context.Context, server *state.Server) {
				registerServer(ctx, server, opts, logger)
			},
			members: make(map[string]*clusterMember),
		})
		clusterTemplates = append(clusterTemplates, clusterConfig.Template)
		trackFeatures(clusterConfig.Template, clusterConfig.SystemType)
	}

	if opts.TestRun && opts.TestSection != "" && len(servers) == 0 && len(clusters) == 0 {
		var sectionNames []string
		for _, config := range serverConfigs {
			sectionNames = append(sectionNames, config.SectionName)
		}
		for _, clusterConfig := range conf.Clusters {
			sectionNames = append(sectionNames, clusterConfig.SectionName)
		}
		logger.PrintError("ERROR - No section named %q (available sections: %s)", opts.TestSection, strings.Join(sectionNames, ", "))
		testRunSuccess = make(chan bool, 1)
		testRunSuccess <- false
		return
	}

	// Servers named in the config are started further down. Cluster members
	// are started by their cluster, so that it can stop them individually.
	configuredServers := servers
	serverSet := state.NewServerSet(servers)
	clustersRefreshed := refreshClusters(ctx, clusters, serverSet, opts, logger, false)
	servers = serverSet.Current()

	if opts.TestRun {
		// A failed refresh has already logged its error
		if clustersRefreshed {
			for _, c := range clusters {
				if c.memberCount() == 0 {
					clustersRefreshed = false
					logger.WithPrefix(c.config.SectionName).PrintError("ERROR - Found no cluster members to monitor")
				}
			}
		}
		if !clustersRefreshed {
			testRunSuccess = make(chan bool, 1)
			testRunSuccess <- false
			return
		}
	}

	if opts.GenerateStatsHelperSql != "" {
		wg.Add(1)
		testRunSuccess = make(chan bool)
		go func() {
			matchingServer := findServerForSection(servers, clusters, opts.GenerateStatsHelperSql)
			if matchingServer == nil {
				fmt.Fprintf(os.Stderr, "ERROR - Specified configuration section name '%s' not known\n", opts.GenerateStatsHelperSql)
				testRunSuccess <- false
			} else {
				output, err := GenerateStatsHelperSql(ctx, matchingServer, opts, logger.WithPrefix(matchingServer.Config.SectionName))
				if err != nil {
					fmt.Fprintf(os.Stderr, "ERROR - %s\n", err)
					testRunSuccess <- false
				} else {
					fmt.Print(output)
					testRunSuccess <- true
				}
			}
			wg.Done()
		}()
		return
	}

	if opts.GenerateExplainAnalyzeHelperSql != "" {
		wg.Add(1)
		testRunSuccess = make(chan bool)
		go func() {
			matchingServer := findServerForSection(servers, clusters, opts.GenerateExplainAnalyzeHelperSql)
			if matchingServer == nil {
				fmt.Fprintf(os.Stderr, "ERROR - Specified configuration section name '%s' not known\n", opts.GenerateExplainAnalyzeHelperSql)
				testRunSuccess <- false
			} else {
				output, err := GenerateExplainAnalyzeHelperSql(ctx, matchingServer, opts, logger.WithPrefix(matchingServer.Config.SectionName))
				if err != nil {
					fmt.Fprintf(os.Stderr, "ERROR - %s\n", err)
					testRunSuccess <- false
				} else {
					fmt.Print(output)
					testRunSuccess <- true
				}
			}
			wg.Done()
		}()
		return
	}

	state.ReadStateFile(servers, opts, logger)

	writeStateFile = func() {
		state.WriteStateFile(serverSet.Current(), opts, logger)
	}

	if opts.TestRun {
		logger.PrintInfo("Running collector test with %s", util.CollectorNameAndVersion)
	}

	checkAllInitialCollectionStatus(ctx, servers, opts, logger)

	// We intentionally don't do a test-run in the normal mode, since we're fine with
	// a later SIGHUP that fixes the config (or a temporarily unreachable server at start)
	if opts.TestRun {
		wg.Add(1)
		// This channel is buffered so the function can exit (and mark the wait group as done)
		// without the caller consuming the channel, e.g. when the context gets canceled
		testRunSuccess = make(chan bool, 1)
		for _, server := range servers {
			registerServer(ctx, server, opts, logger)
		}
		go func() {
			if opts.TestExplain {
				success := true
				for _, server := range servers {
					prefixedLogger := logger.WithPrefix(server.Config.SectionName)
					err := EmitTestExplain(ctx, server, opts, prefixedLogger)
					if err != nil {
						prefixedLogger.PrintError("Failed to run test explain: %s", err)
						success = false
					} else {
						prefixedLogger.PrintInfo("Emitted test explain; check pganalyze EXPLAIN Plans page for result")
					}
				}

				testRunSuccess <- success
			} else if opts.TestRunLogs {
				success := doLogTest(ctx, servers, opts, logger)
				testRunSuccess <- success
			} else {
				var allFullSuccessful bool
				var allActivitySuccessful bool
				allFullSuccessful = CollectAllServers(ctx, servers, opts, logger)
				if ctx.Err() == nil {
					if hasAnyActivityEnabled {
						allActivitySuccessful = CollectActivityFromAllServers(ctx, servers, opts, logger)
					} else {
						allActivitySuccessful = true
					}
				}
				if hasAnyLogsEnabled && ctx.Err() == nil {
					// We intentionally don't fail for the regular test command if the log test fails, since you may not
					// have Log Insights enabled on your plan (which would fail the log test when getting the log grant).
					// In these situations we still want --test to be successful (i.e. issue a reload), but --test-logs
					// would fail (and not reload).
					doLogTest(ctx, servers, opts, logger)
				}

				if ctx.Err() == nil {
					selftest.PrintSummary(servers, logger.Verbose)
				}
				success := allFullSuccessful && allActivitySuccessful
				if success {
					fmt.Fprintln(os.Stderr, "Test successful")
					fmt.Fprintln(os.Stderr)
				}
				testRunSuccess <- success
			}
			wg.Done()
		}()
		return
	}

	if opts.DebugLogs {
		SetupLogCollection(ctx, wg, serverSet, clusterTemplates, opts, logger, hasAnyHeroku, hasAnyGoogleCloudSQL, hasAnyAzureDatabase, hasAnyTembo)

		// Keep running but only running log processing
		keepRunning = true
		return
	}

	if opts.DiscoverLogLocation {
		selfhosted.DiscoverLogLocation(ctx, servers, opts, logger)
		testRunSuccess = make(chan bool, 1)
		testRunSuccess <- true
		return
	}

	// Collection relies on what starting a server sets up, so this needs to
	// happen before the first scheduled run
	for _, server := range configuredServers {
		registerServer(ctx, server, opts, logger)
	}
	for _, c := range clusters {
		c.startMembers()
	}

	scheduler.TenMinute.Schedule(ctx, wg, func(ctx context.Context) {
		checkConfigFileOutdated(configFilename, logger)
		refreshClusters(ctx, clusters, serverSet, opts, logger, true)
		CollectAllServers(ctx, serverSet.Current(), opts, logger)
	}, logger, "full snapshot of all servers")

	if hasAnyLogsEnabled {
		SetupLogCollection(ctx, wg, serverSet, clusterTemplates, opts, logger, hasAnyHeroku, hasAnyGoogleCloudSQL, hasAnyAzureDatabase, hasAnyTembo)
	} else if util.IsHeroku() {
		// Even if logs are deactivated, Heroku still requires us to have a functioning web server
		util.SetupHttpHandlerDummy(ctx, logger)
	}

	if hasAnyActivityEnabled {
		scheduler.TenSecond.Schedule(ctx, wg, func(ctx context.Context) {
			CollectActivityFromAllServers(ctx, serverSet.Current(), opts, logger)
		}, logger, "activity snapshot of all servers")
	}

	// This captures stats every minute, except for minute 10 when full snapshot collection takes over
	scheduler.OneMinute.ScheduleSecondary(ctx, scheduler.TenMinute, wg, func(ctx context.Context) {
		Gather1minStatsFromAllServers(ctx, serverSet.Current(), opts, logger)
	}, logger, "high frequency statistics of all servers")

	keepRunning = true
	return
}

func checkConfigFileOutdated(configFilename string, logger *util.Logger) {
	if !config.ConfigFileOutdated() {
		return
	}
	logger.PrintError("Config file %s has been modified, but the collector is still using the previous version. Run 'pganalyze-collector --reload' to fix this", configFilename)
}

func checkAllInitialCollectionStatus(ctx context.Context, servers []*state.Server, opts state.CollectionOpts, logger *util.Logger) {
	for _, server := range servers {
		var prefixedLogger = logger.WithPrefix(server.Config.SectionName)
		err := checkOneInitialCollectionStatus(ctx, server, opts, prefixedLogger)
		if err != nil {
			prefixedLogger.PrintVerbose("could not check initial collection status: %s", err)
		}
	}
}

func checkOneInitialCollectionStatus(ctx context.Context, server *state.Server, opts state.CollectionOpts, logger *util.Logger) error {
	conn, err := postgres.EstablishConnection(ctx, server, logger, opts, "")
	if err != nil {
		server.SelfTest.MarkCollectionAspectError(state.CollectionAspectMonitoringDbConnection, "%s", err.Error())
		return errors.Wrap(err, "failed to connect to database")
	}
	defer conn.Close()
	server.SelfTest.MarkCollectionAspectOk(state.CollectionAspectMonitoringDbConnection)

	settings, err := postgres.GetSettings(ctx, conn)
	if err != nil {
		return err
	}

	if server.Config.DbDataDirectory == "" {
		// We don't need a mutex here, because we only do this once at startup
		server.Config.DbDataDirectory = postgres.GetDataDirectory(server, settings)
	}

	logsDisabled, logsIgnoreStatement, logsIgnoreDuration, logsDisabledReason := logs.ValidateLogCollectionConfig(server, settings)

	var isIgnoredReplica bool
	var collectionDisabledReason string
	if server.Config.SkipIfReplica {
		isIgnoredReplica, err = postgres.GetIsReplica(ctx, logger, conn)
		if err != nil {
			return err
		}
		if isIgnoredReplica {
			collectionDisabledReason = state.ErrReplicaCollectionDisabled.Error()
		}
	}
	if isIgnoredReplica {
		logger.PrintInfo("All monitoring suspended for this server: %s", collectionDisabledReason)
		server.SelfTest.MarkCollectionSuspended("all monitoring suspended for this server: %s", collectionDisabledReason)
	} else if logsDisabled {
		logger.PrintInfo("Log collection suspended for this server: %s", logsDisabledReason)
	} else if logsIgnoreDuration {
		logger.PrintInfo("Log duration lines will be ignored for this server: %s", logsDisabledReason)
	} else if logsIgnoreStatement {
		logger.PrintInfo("Log statement lines will be ignored for this server: %s", logsDisabledReason)
	}

	logs.SyncLogParser(server, settings)
	parser := server.GetLogParser()
	if parser == nil {
		logger.PrintWarning("Could not initialize log parser for server")
	} else if server.Config.LogOtelServer == "" {
		// Validate that log_line_prefix contains necessary parts, except if we're getting
		// jsonlog data over OpenTelemetry (which always has all we need)
		prefixErr := parser.ValidatePrefix()
		if prefixErr != nil {
			logger.PrintWarning("Checking log_line_prefix: %s", prefixErr)
		}
	}

	server.CollectionStatusMutex.Lock()
	defer server.CollectionStatusMutex.Unlock()
	server.CollectionStatus = state.CollectionStatus{
		LogSnapshotDisabled:       logsDisabled,
		LogSnapshotDisabledReason: logsDisabledReason,
		CollectionDisabled:        isIgnoredReplica,
		CollectionDisabledReason:  collectionDisabledReason,
	}
	server.SetLogIgnoreFlags(logsIgnoreStatement, logsIgnoreDuration)

	return nil
}

func doLogTest(ctx context.Context, servers []*state.Server, opts state.CollectionOpts, logger *util.Logger) bool {
	// Initial test
	hasFailedServers, hasSuccessfulLocalServers := TestLogsForAllServers(ctx, servers, opts, logger)

	// Re-test using lower privileges
	if hasFailedServers {
		return false
	}
	if !hasSuccessfulLocalServers {
		return true
	}

	curUser, err := user.Current()
	if err != nil {
		logger.PrintError("Could not determine current user for privilege drop test")
		return false
	}
	if curUser.Name != "root" {
		// don't print anything here, since it would always be printed during the actual privilege drop run
		return true
	}

	pgaUser, err := user.Lookup("pganalyze")
	if err != nil {
		logger.PrintVerbose("Could not locate pganalyze user, skipping privilege drop test: %s", err)
		return true
	} else if curUser.Uid == pgaUser.Uid {
		logger.PrintVerbose("Current user is already pganalyze user, skipping privilege drop test")
		return true
	}

	uid, _ := strconv.ParseUint(pgaUser.Uid, 10, 32)
	gid, _ := strconv.ParseUint(pgaUser.Gid, 10, 32)
	groupIDStrs, _ := pgaUser.GroupIds()
	var groupIDs []uint32
	for _, groupIDStr := range groupIDStrs {
		groupID, _ := strconv.ParseUint(groupIDStr, 10, 32)
		groupIDs = append(groupIDs, uint32(groupID))
	}
	logger.PrintInfo("Re-running log test with reduced privileges of \"pganalyze\" user (uid = %d, gid = %d)", uid, gid)
	collectorBinaryPath, err := os.Executable()
	if err != nil {
		logger.PrintError("Could not run collector log test as \"pganalyze\" user due to missing executable: %s", err)
		return false
	}
	cmd := exec.Command(collectorBinaryPath, "--test-logs")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{}
	cmd.SysProcAttr.Credential = &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), Groups: groupIDs}
	err = cmd.Run()
	if err != nil {
		logger.PrintError("Could not run collector log test as \"pganalyze\" user: %s", err)
		return false
	}

	return true
}
