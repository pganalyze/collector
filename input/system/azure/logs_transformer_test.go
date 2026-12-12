package azure

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"sync"
	"testing"
	"time"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/logs"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

const transformerTestRecord = `{
	"properties": {
		"timestamp": "2023-02-27 22:21:18.277 UTC",
		"processId": 1984,
		"errorLevel": "LOG",
		"sqlerrcode": "00000",
		"message": "2023-02-27 22:21:18.277 UTC [1984] [user=azuresu,db=postgres,app=[unknown]] LOG:  duration: 0.028 ms  execute <unnamed>: SELECT 1"
	},
	"time": "2023-02-27T22:21:18.277Z",
	"resourceId": "/SUBSCRIPTIONS/00000000-0000-0000-0000-000000000000/RESOURCEGROUPS/TEST/PROVIDERS/MICROSOFT.DBFORPOSTGRESQL/FLEXIBLESERVERS/PGANALYZE-TEST",
	"category": "PostgreSQLLogs",
	"operationName": "LogEvent"
}`

func TestLogTransformerUsesCurrentServers(t *testing.T) {
	var record AzurePostgresLogRecord
	if err := json.Unmarshal([]byte(transformerTestRecord), &record); err != nil {
		t.Fatalf("could not unmarshal test record: %s", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	defer wg.Wait()
	defer cancel()

	serverSet := state.NewServerSet(nil)
	in := make(chan AzurePostgresLogRecord)
	out := make(chan state.ParsedLogStreamItem, 10)
	// A test run is not subject to the cutoff for old log lines
	opts := state.CollectionOpts{TestRun: true}
	setupLogTransformer(ctx, &wg, serverSet, in, out, opts, &util.Logger{Destination: log.New(io.Discard, "", 0)})

	identifier := config.ServerIdentifier{SystemID: "pganalyze-test"}
	server := state.MakeServer(config.ServerConfig{AzureDbServerName: "pganalyze-test", Identifier: identifier}, false)
	server.LogParser = logs.NewLogParser(logs.LogPrefixCustom3, nil, false)
	serverSet.Add(server)

	in <- record
	select {
	case item := <-out:
		if item.Identifier != identifier {
			t.Errorf("got log line for %v, want %v", item.Identifier, identifier)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("got no log line for a server added after the transformer was set up")
	}

	serverSet.Remove(identifier)
	// Sends are unbuffered, so the second send only completes once the
	// transformer is done with the first record
	in <- record
	in <- record
	select {
	case item := <-out:
		t.Fatalf("got log line for %v after the server was removed", item.Identifier)
	default:
	}
}
