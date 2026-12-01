package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

func EstablishConnection(ctx context.Context, server *state.Server, logger *util.Logger, opts state.CollectionOpts, databaseName string) (connection *sql.DB, err error) {
	connection, err = connectToDb(ctx, server.Config, opts, databaseName)
	if err != nil {
		if err.Error() == "pq: SSL is not enabled on the server" && (server.Config.DbSslMode == "prefer" || server.Config.DbSslMode == "") {
			server.Config.DbSslModePreferFailed = true
			connection, err = connectToDb(ctx, server.Config, opts, databaseName)
		}
	}

	if err != nil {
		return
	}

	err = validateConnectionCount(ctx, connection, logger, server.Config.MaxCollectorConnections, opts)
	if err != nil {
		connection.Close()
		return
	}

	err = SetDefaultStatementTimeout(ctx, connection, logger, server)
	if err != nil {
		connection.Close()
		return
	}

	return
}

func connectToDb(ctx context.Context, config config.ServerConfig, opts state.CollectionOpts, databaseName string) (*sql.DB, error) {
	var db *sql.DB
	var iamParams iamConnectionParams
	var err error

	driverName := "postgres"
	if config.DbUseIamAuth {
		driverName, iamParams, err = getIamConnectionParams(ctx, config)
		if err != nil {
			return nil, err
		}
	}

	connectString, err := config.GetPqOpenString(databaseName, iamParams.passwordOverride, iamParams.hostOverride, iamParams.sslmodeOverride)
	if err != nil {
		return nil, err
	}
	connectString += " application_name=" + opts.CollectorApplicationName

	db, err = sql.Open(driverName, connectString)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func validateConnectionCount(ctx context.Context, connection *sql.DB, logger *util.Logger, maxCollectorConnections int, opts state.CollectionOpts) error {
	var connectionCount int

	err := connection.QueryRowContext(ctx, "SELECT /* pganalyze-collector */ pg_catalog.count(*) FROM pg_catalog.pg_stat_activity WHERE application_name = '"+opts.CollectorApplicationName+"'").Scan(&connectionCount)
	if err != nil {
		return err
	}

	if connectionCount > maxCollectorConnections {
		return fmt.Errorf("Too many open monitoring connections (current: %d, maximum allowed: %d), exiting", connectionCount, maxCollectorConnections)
	}

	return nil
}

func SetStatementTimeout(ctx context.Context, connection *sql.DB, statementTimeoutMs int32) error {
	_, err := connection.ExecContext(ctx, fmt.Sprintf("SET /* pganalyze-collector */ statement_timeout = %d", statementTimeoutMs))
	if err != nil {
		return err
	}

	return nil
}

func SetDefaultStatementTimeout(ctx context.Context, connection *sql.DB, logger *util.Logger, server *state.Server) error {
	statementTimeoutMs := server.Grant.Load().Config.Features.StatementTimeoutMs
	if statementTimeoutMs == 0 { // Default value
		statementTimeoutMs = 30000
	}

	// Assume anything below 100ms to be set in error - its not reasonable to have our queries run faster than that
	if statementTimeoutMs < 100 {
		logger.PrintVerbose("Ignoring invalid statement timeout of %dms (set it to at least 100ms)", statementTimeoutMs)
		return nil
	}

	err := SetStatementTimeout(ctx, connection, statementTimeoutMs)
	if err != nil {
		return err
	}

	return nil
}

func SetQueryTextStatementTimeout(ctx context.Context, connection *sql.DB, logger *util.Logger, server *state.Server) error {
	queryTextStatementTimeoutMs := server.Grant.Load().Config.Features.StatementTimeoutMsQueryText
	if queryTextStatementTimeoutMs == 0 { // Default value
		queryTextStatementTimeoutMs = 120000
	}

	err := SetStatementTimeout(ctx, connection, queryTextStatementTimeoutMs)
	if err != nil {
		return err
	}

	return nil
}
