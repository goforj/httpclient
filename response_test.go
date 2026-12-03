package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/imroc/req/v3"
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

	client := New(BaseURL(server.URL))
	response, err := client.Send(t.Context(), http.MethodGet, "/item")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK || string(body) != "fresh" {
		t.Fatalf("response = %d %q, err = %v", response.StatusCode, body, err)
	}

	fresh, err := client.Send(t.Context(), http.MethodGet, "/item", Header("If-None-Match", response.Header.Get("ETag")))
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

	response, err := New().Send(t.Context(), http.MethodGet, server.URL, Timeout(3*time.Second))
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

// TestSendClosesDiscardedBody covers a streaming reply rejected by response middleware.
func TestSendClosesDiscardedBody(t *testing.T) {
	body := &trackedResponseBody{Reader: strings.NewReader("reply")}
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: body, Request: request}, nil
	})
	errRejected := errors.New("rejected response")
	response, err := New(Transport(transport)).Send(t.Context(), http.MethodGet, "http://example.test", Before(func(r *req.Request) {
		r.OnAfterResponse(func(*req.Client, *req.Response) error { return errRejected })
	}))
	if response != nil || !errors.Is(err, errRejected) || !body.closed {
		t.Fatalf("response = %v, err = %v, closed = %v", response, err, body.closed)
	}
}

// TestSendRequestOptionFailure verifies early request failures are returned to the caller.
func TestSendRequestOptionFailure(t *testing.T) {
	_, err := New().Send(t.Context(), http.MethodGet, "http://example.test", DumpToFile(filepath.Join(t.TempDir(), "missing", "dump.txt")))
	if err == nil {
		t.Fatal("Send accepted the invalid dump path")
	}
}

// trackedResponseBody records whether a streaming reply was released.
type trackedResponseBody struct {
	io.Reader
	closed bool
}

// Close records that the body is no longer needed.
func (body *trackedResponseBody) Close() error {
	body.closed = true
	return nil
}

// TestDoUsesCallerContextValues verifies that explicit caller values take priority.
func TestDoUsesCallerContextValues(t *testing.T) {
	type contextKey struct{}
	key := contextKey{}
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if got := request.Context().Value(key); got != "caller" {
			t.Errorf("request context value = %v", got)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: request}, nil
	})
	client := New(Transport(transport))
	request := client.Req().R().SetURL("http://example.test").SetContextData(key, "request")
	request.Method = http.MethodGet
	if _, _, err := Do[string](context.WithValue(t.Context(), key, "caller"), request); err != nil {
		t.Fatal(err)
	}
}
