package runner

import (
	"context"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/output"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

// initServerConfig returns the given config with its API clients set up.
func initServerConfig(ctx context.Context, cfg config.ServerConfig, logger *util.Logger) config.ServerConfig {
	prefixedLogger := logger.WithPrefix(cfg.SectionName)
	prefixedLogger.PrintVerbose("Identified as api_system_type: %s, api_system_scope: %s, api_system_id: %s", cfg.SystemType, cfg.SystemScope, cfg.SystemID)

	result := cfg
	result.HTTPClient = config.CreateHTTPClient(cfg, prefixedLogger, false)
	result.HTTPClientWithRetry = config.CreateHTTPClient(cfg, prefixedLogger, true)
	if cfg.OtelExporterOtlpEndpoint != "" {
		var err error
		result.OTelTracingProvider, result.OTelTracingProviderShutdownFunc, err = config.CreateOTelTracingProvider(ctx, cfg)
		logger.PrintVerbose("Initializing OpenTelemetry tracing provider with endpoint: %s", cfg.OtelExporterOtlpEndpoint)
		if err != nil {
			logger.PrintError("Failed to initialize OpenTelemetry tracing provider, disabling exports: %s", err)
		}
	}
	return result
}

// shutdownServerConfig releases what initServerConfig set up.
func shutdownServerConfig(ctx context.Context, cfg config.ServerConfig, logger *util.Logger) {
	if cfg.OTelTracingProviderShutdownFunc == nil {
		return
	}
	if err := cfg.OTelTracingProviderShutdownFunc(ctx); err != nil {
		logger.PrintError("Failed to shutdown OpenTelemetry tracing provider: %s", err)
	}
}

// registerServer sets up the background work that exchanges data with the
// pganalyze API for one server. The work stops when ctx is canceled.
func registerServer(ctx context.Context, server *state.Server, opts state.CollectionOpts, logger *util.Logger) {
	if opts.ForceEmptyGrant {
		return
	}
	setupWebsocket(ctx, server, opts, logger)
	output.StartSnapshotUpload(ctx, server, opts, logger)
	if !opts.TestRun {
		startQueryRunner(ctx, server, opts, logger)
	}
}
