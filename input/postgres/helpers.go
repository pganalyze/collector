package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/guregu/null"
	"github.com/pganalyze/collector/state"
)

func unpackPostgresOidArray(input null.String) (result []state.Oid) {
	if !input.Valid {
		return
	}

	for _, cstr := range strings.Split(strings.Trim(input.String, "{}"), ",") {
		cint, _ := strconv.ParseInt(cstr, 10, 64)
		result = append(result, state.Oid(cint))
	}

	return
}

func unpackPostgresRelOptions(options []string) map[string]string {
	result := make(map[string]string, len(options))
	for _, option := range options {
		name, value, _ := strings.Cut(option, "=")
		result[name] = value
	}
	return result
}

const resolveToastSQL string = `
SELECT /* pganalyze-collector */ n.nspname, c.relname
  FROM pg_catalog.pg_class c
	JOIN pg_catalog.pg_namespace n ON (n.oid = c.relnamespace)
 WHERE reltoastrelid = (SELECT c2.oid
	                        FROM pg_catalog.pg_class c2
                          JOIN pg_catalog.pg_namespace n2 ON (n2.oid = c2.relnamespace)
                         WHERE n2.nspname = 'pg_toast' AND c2.relname = $1)
`

func resolveToastTable(ctx context.Context, db *sql.DB, toastName string) (string, string, error) {
	var schemaName, relationName string
	err := db.QueryRowContext(ctx, resolveToastSQL, toastName).Scan(&schemaName, &relationName)
	if err != nil {
		return "", "", err
	}
	return schemaName, relationName, nil
}

const settingValueSQL string = `
SELECT /* pganalyze-collector */ setting
	FROM pg_settings
 WHERE name = '%s'`

var ErrUnknownSetting = errors.New("Setting is not defined")

// GetPostgresSetting - gets the current value of the specified setting
//
// Returns ErrUnknownSetting when the setting is not available, as is typically
// the case with extension settings when the extension isn't loaded, or if the
// setting is not supported on the Postgres version.
func GetPostgresSetting(ctx context.Context, db *sql.DB, settingName string) (string, error) {
	var value string

	err := db.QueryRow(fmt.Sprintf(settingValueSQL, settingName)).Scan(&value)
	if err == sql.ErrNoRows {
		return "", ErrUnknownSetting
	} else if err != nil {
		return "", fmt.Errorf("Could not read \"%s\" setting: %s", settingName, err)
	}

	return value, nil
}
