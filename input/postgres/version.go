package postgres

import (
	"context"
	"database/sql"
	"strings"

	"github.com/pganalyze/collector/state"
)

// getPostgresVersion - Reads the version of the connected PostgreSQL server
func getPostgresVersion(ctx context.Context, db *sql.DB) (version state.PostgresVersion, err error) {
	err = db.QueryRowContext(ctx, "SELECT /* pganalyze-collector */ pg_catalog.version()").Scan(&version.Full)
	if err != nil {
		return
	}
	version.IsEPAS = strings.Contains(version.Full, "EnterpriseDB Advanced Server")

	err = db.QueryRowContext(ctx, "SHOW /* pganalyze-collector */ server_version").Scan(&version.Short)
	if err != nil {
		return
	}

	err = db.QueryRowContext(ctx, "SHOW /* pganalyze-collector */ server_version_num").Scan(&version.Numeric)
	if err != nil {
		return
	}

	isAwsAurora, err := GetIsAwsAurora(ctx, db)
	if err != nil {
		return
	}
	version.IsAwsAurora = isAwsAurora

	if isAwsAurora {
		// server_version only reflects the community minor release, but Aurora patch
		// releases (e.g. 18.6.2) may include backported security fixes. Not being able to
		// determine this is non-fatal, we just treat the server as the community minor release.
		var auroraVersion string
		if db.QueryRowContext(ctx, "SELECT /* pganalyze-collector */ pg_catalog.aurora_version()").Scan(&auroraVersion) == nil {
			version.AuroraVersion = auroraVersion
		}
	}

	isAlloyDB, err := GetIsAlloyDB(ctx, db)
	if err != nil {
		return
	}
	version.IsAlloyDB = isAlloyDB

	return
}

func GetIsAwsAurora(ctx context.Context, db *sql.DB) (bool, error) {
	var isAurora bool
	err := db.QueryRowContext(ctx, "SELECT /* pganalyze-collector */ pg_catalog.count(1) = 1 FROM pg_settings WHERE name = 'rds.extensions' AND setting LIKE '%aurora_stat_utils%'").Scan(&isAurora)
	return isAurora, err
}

func GetIsAlloyDB(ctx context.Context, db *sql.DB) (bool, error) {
	var isAlloyDB bool
	err := db.QueryRowContext(ctx, "SELECT /* pganalyze-collector */ pg_catalog.count(1) >= 1 FROM pg_settings WHERE name LIKE 'alloydb.%'").Scan(&isAlloyDB)
	return isAlloyDB, err
}
