package tembo

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

type closeTracker struct {
	io.Reader
	closed atomic.Bool
}

func (c *closeTracker) Close() error {
	c.closed.Store(true)
	return nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func clientWith(status int, body string, tracker *closeTracker) http.Client {
	return http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		tracker.Reader = strings.NewReader(body)
		return &http.Response{StatusCode: status, Body: tracker, Header: http.Header{}, Request: r}, nil
	})}
}

func TestGetSystemInfoClosesBody(t *testing.T) {
	tr := &closeTracker{}
	client := clientWith(200, `{"status":"success","data":{"result":[]}}`, tr)
	if _, err := getSystemInfo(context.Background(), "http://example.invalid/?query=", "up", client, nil); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if !tr.closed.Load() {
		t.Error("response body was not closed")
	}
}

func TestGetSystemInfoNonOKStatus(t *testing.T) {
	tr := &closeTracker{}
	client := clientWith(503, `upstream unavailable`, tr)
	_, err := getSystemInfo(context.Background(), "http://example.invalid/?query=", "up", client, nil)
	if err == nil {
		t.Error("expected an error for HTTP 503")
	} else if !strings.Contains(err.Error(), "503") {
		t.Errorf("error should mention the status code, got: %s", err)
	}
	if !tr.closed.Load() {
		t.Error("response body was not closed")
	}
}
