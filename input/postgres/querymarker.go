package postgres

import (
	"strings"
)

const queryMarker string = "/* pganalyze-collector */"

func collectorStatement(query string) bool {
	return strings.Contains(query, queryMarker)
}
