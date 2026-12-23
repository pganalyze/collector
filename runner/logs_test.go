package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/input/system/planetscale"
	"github.com/pganalyze/collector/logs"
	"github.com/pganalyze/collector/output/pganalyze_collector"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

func TestLogTestTimeout(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.ServerConfig
		want time.Duration
	}{
		{name: "default when unset", cfg: config.ServerConfig{}, want: 10 * time.Second},
		{name: "self_hosted uses default", cfg: config.ServerConfig{SystemType: "self_hosted"}, want: 10 * time.Second},
		{name: "supabase gets a longer default", cfg: config.ServerConfig{SystemType: "supabase"}, want: 30 * time.Second},
		{name: "explicit override wins", cfg: config.ServerConfig{LogTestTimeoutSecs: 45}, want: 45 * time.Second},
		{name: "explicit override wins over supabase default", cfg: config.ServerConfig{SystemType: "supabase", LogTestTimeoutSecs: 11}, want: 11 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logTestTimeout(tt.cfg); got != tt.want {
				t.Errorf("logTestTimeout() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Serves a single log line in the format of the PlanetScale logs API, and
// counts the requests it gets
func newLogDownloadSource(requests *atomic.Int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		now := time.Now().UTC()
		json.NewEncoder(w).Encode(planetscale.LogEntry{
			Time:      now.Format(time.RFC3339Nano),
			StreamID:  "stream-1",
			Msg:       fmt.Sprintf("[POSTGRES] %s [1] LOG:  checkpoint starting: time", now.Format("2006-01-02 15:04:05.000 MST")),
			Component: "postgres",
			Role:      "primary",
			BranchID:  "branch-123",
			Pod:       "pod-1",
		})
	}))
}

func TestDownloadLogsForServerWithoutGrant(t *testing.T) {
	tests := []struct {
		name string
		opts state.CollectionOpts
	}{
		{name: "--test-logs", opts: state.CollectionOpts{TestRun: true, TestRunLogs: true, ForceEmptyGrant: true, SubmitCollectedData: true}},
		{name: "--dry-run-logs", opts: state.CollectionOpts{TestRun: true, TestRunLogs: true, ForceEmptyGrant: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			logSource := newLogDownloadSource(&requests)
			defer logSource.Close()

			server := state.MakeServer(config.ServerConfig{
				PlanetScaleOrg:         "org",
				PlanetScaleDatabase:    "database",
				PlanetScaleBranch:      "branch",
				PlanetScaleTokenID:     "token-id",
				PlanetScaleTokenSecret: "token-secret",
				PlanetScaleLogsURL:     logSource.URL,
				HTTPClient:             http.DefaultClient,
			}, true)
			server.LogPrevState.PlanetScale.BranchID = "branch-123"
			server.LogPrevState.PlanetScale.Signature = "test-sig"
			server.LogPrevState.PlanetScale.Expiry = time.Now().Add(1 * time.Hour).Unix()
			server.LogParser = logs.NewLogParser("[POSTGRES] %m [%p] ", nil, false)
			var output bytes.Buffer
			logger := &util.Logger{Destination: log.New(&output, "", 0)}

			_, success, err := downloadLogsForServer(context.Background(), server, tt.opts, logger)

			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}
			if requests.Load() == 0 {
				t.Errorf("expected logs to be downloaded, but the log source got no requests")
			}
			if !success {
				t.Errorf("expected the log download to be reported as successful")
			}
			if !tt.opts.SubmitCollectedData && !strings.Contains(output.String(), "Collected compact logs snapshot successfully") {
				t.Errorf("expected the collected log snapshot to be reported, got:\n%s", output.String())
			}
		})
	}
}

func TestProcessLogStreamWithoutGrant(t *testing.T) {
	server := state.MakeServer(config.ServerConfig{}, false)
	var output bytes.Buffer
	logger := &util.Logger{Destination: log.New(&output, "", 0)}
	now := time.Now()
	logLines := []state.LogLine{{
		CollectedAt: now.Add(-5 * time.Second),
		LogLevel:    pganalyze_collector.LogLineInformation_LOG,
		Content:     "checkpoint starting: time\n",
	}}
	// --benchmark
	opts := state.CollectionOpts{ForceEmptyGrant: true}

	processLogStream(context.Background(), server, logLines, now, opts, logger, nil, nil)

	if !strings.Contains(output.String(), "Collected compact logs snapshot successfully") {
		t.Errorf("expected the collected log snapshot to be reported, got:\n%s", output.String())
	}
}
