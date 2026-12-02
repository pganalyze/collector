package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

const bufferCacheExtensionSQL string = `
SELECT /* pganalyze-collector */ COALESCE((
	SELECT nspname
	FROM pg_catalog.pg_extension
	INNER JOIN pg_catalog.pg_namespace n ON extnamespace = n.oid
	WHERE extname = 'pg_buffercache'
), '')
`

const bufferCacheSizeSQL string = `
SELECT /* pganalyze-collector */ pg_catalog.pg_size_bytes(unit) * pg_catalog.pg_size_bytes(setting) / 1024 / 1024 / 1024
FROM pg_catalog.pg_settings
WHERE name = 'shared_buffers'
`

// https://www.postgresql.org/docs/current/pgbuffercache.html
const bufferCacheSQL string = `
SELECT /* pganalyze-collector */ reldatabase, relfilenode, count(*) * current_setting('block_size')::int
FROM %s.pg_buffercache
WHERE reldatabase IS NOT NULL -- filters out unused pages
GROUP BY 1, 2
`

func GetBufferCache(ctx context.Context, server *state.Server, logger *util.Logger, opts state.CollectionOpts) (bufferCache state.BufferCache) {
	start := time.Now()
	bufferCache = make(state.BufferCache)
	db, err := EstablishConnection(ctx, server, logger, opts, "")
	if err != nil {
		logger.PrintError("GetBufferCache: %s", err)
		return
	}
	defer db.Close()

	schemaName := ""
	db.QueryRowContext(ctx, bufferCacheExtensionSQL).Scan(&schemaName)
	if schemaName == "" {
		return
	}

	sizeGB := 0
	db.QueryRowContext(ctx, bufferCacheSizeSQL).Scan(&sizeGB)
	if sizeGB > server.Config.MaxBufferCacheMonitoringGB {
		if opts.TestRun {
			logger.PrintWarning("GetBufferCache: skipping collection. To enable, set max_buffer_cache_monitoring_gb to a value over %d", sizeGB)
		}
		return
	}

	rows, err := db.QueryContext(ctx, fmt.Sprintf(bufferCacheSQL, schemaName))
	if err != nil {
		logger.PrintError("GetBufferCache: %s", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var reldatabase state.Oid
		var relfilenode state.Oid
		var bytes int64
		err = rows.Scan(&reldatabase, &relfilenode, &bytes)
		if err != nil {
			logger.PrintError("GetBufferCache: %s", err)
			return
		}
		b, ok := bufferCache[reldatabase]
		if ok {
			b[relfilenode] = bytes
		} else {
			bufferCache[reldatabase] = map[state.Oid]int64{relfilenode: bytes}
		}
	}

	logger.PrintVerbose("GetBufferCache: finished after %s", time.Since(start))
	return
}
