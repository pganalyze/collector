package output

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/pganalyze/collector/config"
	"github.com/pganalyze/collector/state"
	"github.com/pganalyze/collector/util"
)

func TestUploadHTTPRefreshesInvalidS3Grant(t *testing.T) {
	var grantRequests atomic.Int32
	localDir := t.TempDir() + string(os.PathSeparator)
	ts := newGrantTestServer(t, localDir, &grantRequests)
	server := newDisconnectedUploadServer(ts)
	server.Grant.Store(&state.Grant{ValidConfig: true})

	err := uploadViaWebsocketOrHttp(context.Background(), server, newGrantTestLogger(), state.CollectionOpts{}, []byte("snapshot"), "snapshot-id", time.Second)
	if err != nil {
		t.Fatalf("uploadViaWebsocketOrHttp returned an error: %v", err)
	}
	if got := grantRequests.Load(); got != 1 {
		t.Fatalf("grant requests = %d, want 1", got)
	}
	if !server.Grant.Load().ValidForS3Until.After(time.Now()) {
		t.Fatal("refreshed grant is not valid for S3")
	}
	if _, err := os.Stat(filepath.Join(localDir, "snapshot-id")); err != nil {
		t.Fatalf("expected HTTP upload to use the refreshed grant: %v", err)
	}
}

func TestUploadHTTPReusesValidS3Grant(t *testing.T) {
	var grantRequests atomic.Int32
	localDir := t.TempDir() + string(os.PathSeparator)
	ts := newGrantTestServer(t, localDir, &grantRequests)
	server := newDisconnectedUploadServer(ts)
	server.Grant.Store(&state.Grant{
		ValidConfig:     true,
		ValidForS3Until: time.Now().Add(time.Hour),
		LocalDir:        localDir,
	})

	err := uploadViaWebsocketOrHttp(context.Background(), server, newGrantTestLogger(), state.CollectionOpts{}, []byte("snapshot"), "snapshot-id", time.Second)
	if err != nil {
		t.Fatalf("uploadViaWebsocketOrHttp returned an error: %v", err)
	}
	if got := grantRequests.Load(); got != 0 {
		t.Fatalf("grant requests = %d, want 0", got)
	}
}

func TestUploadHealthyWebSocketDoesNotFetchHTTPGrant(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var grantRequests atomic.Int32
	upgrader := websocket.Upgrader{}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/snapshots/grant" {
			grantRequests.Add(1)
			http.Error(w, "unexpected grant request", http.StatusInternalServerError)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_, _, _ = conn.ReadMessage()
		<-ctx.Done()
	}))
	defer func() {
		cancel()
		ts.Close()
	}()

	logger := newGrantTestLogger()
	server := state.MakeServer(config.ServerConfig{
		APIBaseURL:          ts.URL,
		HTTPClientWithRetry: ts.Client(),
	}, false)
	server.WebSocket = util.NewReconnectingSocket(
		ctx,
		logger,
		websocket.Dialer{},
		"ws"+strings.TrimPrefix(ts.URL, "http"),
		make(map[string][]string),
		time.Hour,
		time.Hour,
	)
	server.Grant.Store(&state.Grant{ValidConfig: true})

	if err := server.WebSocket.Connect(ctx); err != nil {
		t.Fatalf("could not connect WebSocket: %v", err)
	}
	if err := EnsureGrant(ctx, server, state.CollectionOpts{}, logger, true); err != nil {
		t.Fatalf("EnsureGrant returned an error for a healthy WebSocket: %v", err)
	}
	if err := uploadViaWebsocketOrHttp(ctx, server, logger, state.CollectionOpts{}, []byte("snapshot"), "snapshot-id", time.Second); err != nil {
		t.Fatalf("uploadViaWebsocketOrHttp returned an error: %v", err)
	}
	if got := grantRequests.Load(); got != 0 {
		t.Fatalf("grant requests = %d, want 0", got)
	}
}

func newDisconnectedUploadServer(ts *httptest.Server) *state.Server {
	server := state.MakeServer(config.ServerConfig{
		APIBaseURL:          ts.URL,
		HTTPClientWithRetry: ts.Client(),
		APIDisableWebsocket: true,
	}, false)
	server.WebSocket = &util.ReconnectingSocket{}
	return server
}

func newGrantTestServer(t *testing.T, localDir string, requests *atomic.Int32) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/snapshots/grant" {
			http.NotFound(w, r)
			return
		}
		requests.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"local_dir": localDir}); err != nil {
			t.Errorf("could not encode grant response: %v", err)
		}
	}))
	t.Cleanup(ts.Close)
	return ts
}

func newGrantTestLogger() *util.Logger {
	return &util.Logger{Destination: log.New(io.Discard, "", 0)}
}
