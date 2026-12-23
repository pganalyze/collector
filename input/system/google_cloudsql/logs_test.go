package google_cloudsql

import (
	"encoding/json"
	"io"
	"log"
	"testing"
	"time"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

func cloudSQLMessage(t *testing.T, databaseID string, timestamp time.Time) []byte {
	data, err := json.Marshal(googleLogMessage{
		LogName:     "projects/my-project/logs/cloudsql.googleapis.com%2Fpostgres.log",
		Resource:    googleLogResource{ResourceType: "cloudsql_database", Labels: map[string]string{"database_id": databaseID}},
		TextPayload: "2026-01-01 00:00:00.000 UTC [1]: LOG:  checkpoint starting: time",
		Timestamp:   timestamp.Format(time.RFC3339Nano),
	})
	if err != nil {
		t.Fatalf("could not build message: %s", err)
	}
	return data
}

func TestHandlePubSubMessage(t *testing.T) {
	maxAge := 5 * time.Minute
	recent := time.Now()
	old := time.Now().Add(-1 * time.Hour)
	daemon := state.CollectionOpts{}
	testRun := state.CollectionOpts{TestRun: true}

	tests := []struct {
		name     string
		data     []byte
		opts     state.CollectionOpts
		wantItem bool
		wantAck  bool
	}{
		{name: "known server", data: cloudSQLMessage(t, "my-project:my-instance", recent), opts: daemon, wantItem: true, wantAck: true},
		{name: "recent message for unknown server", data: cloudSQLMessage(t, "my-project:other-instance", recent), opts: daemon, wantAck: false},
		{name: "old message for unknown server", data: cloudSQLMessage(t, "my-project:other-instance", old), opts: daemon, wantAck: true},
		{name: "invalid message", data: []byte("not json"), opts: daemon, wantAck: true},
		// Acknowledged messages are not delivered again, so a test run must not
		// acknowledge anything a collector running in the background should get
		{name: "known server in test run", data: cloudSQLMessage(t, "my-project:my-instance", recent), opts: testRun, wantItem: true, wantAck: false},
		{name: "recent message for unknown server in test run", data: cloudSQLMessage(t, "my-project:other-instance", recent), opts: testRun, wantAck: false},
		{name: "old message for unknown server in test run", data: cloudSQLMessage(t, "my-project:other-instance", old), opts: testRun, wantAck: false},
		{name: "invalid message in test run", data: []byte("not json"), opts: testRun, wantAck: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := state.MakeServer(config.ServerConfig{GcpProjectID: "my-project", GcpCloudSQLInstanceID: "my-instance"}, false)
			logger := &util.Logger{Destination: log.New(io.Discard, "", 0)}

			item, ack := handlePubSubMessage(tt.data, []*state.Server{server}, maxAge, tt.opts, logger)

			if (item != nil) != tt.wantItem {
				t.Errorf("got log line %v, want log line: %t", item, tt.wantItem)
			}
			if item != nil && item.Server != server {
				t.Errorf("log line assigned to the wrong server")
			}
			if ack != tt.wantAck {
				t.Errorf("ack = %t, want %t", ack, tt.wantAck)
			}
		})
	}
}
