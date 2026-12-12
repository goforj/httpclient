package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestSendConditionalResponse shows how to handle an ETag and 304 through the standard response.
func TestSendConditionalResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v1"`)
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte("fresh"))
	}))
	t.Cleanup(server.Close)

	client := New().BaseURL(server.URL)
	response, err := client.Send(t.Context(), http.MethodGet, "/item")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK || string(body) != "fresh" {
		t.Fatalf("response = %d %q, err = %v", response.StatusCode, body, err)
	}

	fresh, err := client.Header("If-None-Match", response.Header.Get("ETag")).Send(t.Context(), http.MethodGet, "/item")
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Body.Close()
	if fresh.StatusCode != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", fresh.StatusCode)
	}
}

// TestSendStreamsBody verifies that the caller can read before the server finishes the response.
func TestSendStreamsBody(t *testing.T) {
	finish := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "first")
		_ = http.NewResponseController(w).Flush()
		select {
		case <-finish:
			_, _ = io.WriteString(w, "second")
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(server.Close)
	released := false
	defer func() {
		if !released {
			close(finish)
		}
	}()

	response, err := New().Timeout(3*time.Second).Send(t.Context(), http.MethodGet, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	first := make([]byte, len("first"))
	if _, err := io.ReadFull(response.Body, first); err != nil || string(first) != "first" {
		t.Fatalf("first chunk = %q, err = %v", first, err)
	}
	close(finish)
	released = true
	rest, err := io.ReadAll(response.Body)
	if err != nil || string(rest) != "second" {
		t.Fatalf("rest = %q, err = %v", rest, err)
	}
}

// TestResponseShapes preserves raw byte aliases and empty collection semantics.
func TestResponseShapes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bytes":
			w.Write([]byte{0xff, 0, 1})
		case "/empty":
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "private message", http.StatusBadGateway)
		}
	}))
	defer server.Close()
	type blob []byte
	var client *Client
	raw, err := client.Get[blob](t.Context(), server.URL+"/bytes")
	if err != nil || string(raw) != "\xff\x00\x01" {
		t.Fatalf("%v %v", raw, err)
	}
	records, err := client.Get[map[string]int](t.Context(), server.URL+"/empty")
	if err != nil || records == nil || len(records) != 0 {
		t.Fatal(records, err)
	}
	_, err = client.Get[string](t.Context(), server.URL)
	if err == nil || err.Error() != "httpclient: HTTP 502 Bad Gateway" {
		t.Fatal(err)
	}
}

// TestHTTP2Cancellation verifies the caller can stop a typed read after the
// server sends headers and that the same client can still make another request.
func TestHTTP2Cancellation(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("unexpected protocol %s", r.Proto)
		}
		if r.URL.Path == "/ready" {
			io.WriteString(w, "ready")
			return
		}
		w.Header().Set("X-Request-Id", "download")
		io.WriteString(w, "partial")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		<-r.Context().Done()
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()
	client := New().Transport(server.Client().Transport).BaseURL(server.URL)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var meta ResponseMetadata
	body, err := client.CaptureResponse(&meta).RetryCount(1).RetryCondition(func(resp *http.Response, err error) bool {
		cancel()
		return false
	}).Get[string](ctx, "/download")
	if !errors.Is(err, context.Canceled) || body != "" || meta.Header.Get("X-Request-Id") != "download" {
		t.Fatalf("body %q, headers %v, err %v", body, meta.Header, err)
	}
	if got, err := client.Get[string](t.Context(), "/ready"); err != nil || got != "ready" {
		t.Fatal(got, err)
	}
}
