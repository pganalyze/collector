package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"github.com/guregu/null"
	"github.com/lib/pq"
	pg_query "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protopath"
	"google.golang.org/protobuf/reflect/protorange"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func RunExplainAnalyzeForQueryRun(ctx context.Context, db *sql.DB, query string, parameters []null.String, parameterTypes []string, marker string) (result string, err error) {
	err = validateQuery(query)
	if err != nil {
		return
	}

	// Warm up caches without collecting timing info (slightly faster)
	warmupResult, err := runExplainAnalyze(ctx, db, query, parameters, parameterTypes, []string{"ANALYZE", "TIMING OFF"}, marker)
	if err != nil {
		if !isStatementTimeout(err) {
			return
		}

		// Run again if it was a timeout error, to make sure we got the caches warmed up all the way
		warmupResult, err = runExplainAnalyze(ctx, db, query, parameters, parameterTypes, []string{"ANALYZE", "TIMING OFF"}, marker)
		if err != nil {
			if !isStatementTimeout(err) {
				return
			}

			// If it timed out again, capture a non-ANALYZE EXPLAIN instead
			return runExplainAnalyze(ctx, db, query, parameters, parameterTypes, []string{}, marker)
		}
	}

	// Run EXPLAIN ANALYZE once more to get a warm cache result (this is the one we return)
	result, err = runExplainAnalyze(ctx, db, query, parameters, parameterTypes, []string{"ANALYZE", "BUFFERS"}, marker)
	if err != nil && isStatementTimeout(err) {
		// If the final run timed out (e.g. due to the overhead of timing collection), fall
		// back to the successful warm-up result instead of discarding it
		return warmupResult, nil
	}

	return
}

func isStatementTimeout(err error) bool {
	return strings.Contains(err.Error(), "statement timeout")
}

func runExplainAnalyze(ctx context.Context, db *sql.DB, query string, parameters []null.String, parameterTypes []string, analyzeFlags []string, marker string) (explainOutput string, err error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, "SELECT "+marker+" pganalyze.explain_analyze($1, $2, $3, $4)", query, pq.Array(parameters), pq.Array(parameterTypes), pq.Array(analyzeFlags)).Scan(&explainOutput)

	return
}

func validateQuery(query string) error {
	parseResult, err := pg_query.Parse(query)
	if err != nil {
		return fmt.Errorf("query is not permitted to run - failed to parse")
	}
	if len(parseResult.Stmts) != 1 {
		return fmt.Errorf("query is not permitted to run - multi-statement query string")
	}

	stmt := parseResult.Stmts[0].Stmt.Node
	switch stmt.(type) {
	case *pg_query.Node_SelectStmt:
		// Allowed, continue
		// Note that we permit wCTEs here (for now), and instead rely on the read-only transaction to block them
	case *pg_query.Node_InsertStmt, *pg_query.Node_UpdateStmt, *pg_query.Node_DeleteStmt:
		return fmt.Errorf("query is not permitted to run - DML statement")
	default:
		return fmt.Errorf("query is not permitted to run - utility statement")
	}

	err = validateBlockedFunctions(parseResult)
	if err != nil {
		return err
	}

	return nil
}

var blockedFunctions = []string{
	// Blocked because these functions allow exfiltrating data to external servers
	"dblink",
	"dblink_connect",
	"dblink_exec",
	// Blocked because these functions allow executing arbitrary SQL as input (which can workaround other checks)
	"crosstab",
	"crosstab2",
	"crosstab3",
	"crosstab4",
	"xpath_table",
}

func validateBlockedFunctions(parseResult *pg_query.ParseResult) error {
	return walkParseTree(parseResult, func(nodeType string, node proto.Message) error {
		if nodeType != "FuncCall" {
			return nil
		}

		f := node.(*pg_query.FuncCall)
		// The funcname field can be optionally schema qualified, so we take the last item in the list of names
		nameNode := f.Funcname[len(f.Funcname)-1]
		name := nameNode.GetString_().Sval

		if slices.Contains(blockedFunctions, name) {
			return fmt.Errorf("query is not permitted to run - function not allowed: %s", name)
		}
		return nil
	})
}

type treeWalker func(nodeType string, node proto.Message) error

func walkParseTree(parseResult *pg_query.ParseResult, fn treeWalker) error {
	return protorange.Range(parseResult.ProtoReflect(), func(p protopath.Values) error {
		last := p.Index(-1)
		m, ok := last.Value.Interface().(protoreflect.Message)
		if ok {
			err := fn(string(m.Descriptor().Name()), m.Interface())
			if err != nil {
				return err
			}
		}
		return nil
	})
}
