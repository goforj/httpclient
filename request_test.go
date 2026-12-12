package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestRedirectScope verifies that credentials stay on the original origin unless explicitly allowed.
func TestRedirectScope(t *testing.T) {
	var visits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		visits.Add(1)
		fmt.Fprint(w, "other")
	}))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", 302)
		case "/local":
			http.Redirect(w, r, "/done", 302)
		case "/done":
			fmt.Fprint(w, r.Header.Get("Authorization"))
		default:
			http.Redirect(w, r, other.URL, 307)
		}
	}))
	defer first.Close()
	client := New().BaseURL(first.URL)
	allow := client.Redirect(func(*http.Request, []*http.Request) error { return nil })
	for _, c := range []*Client{client, allow.Redirect(nil), new(Client).BaseURL(first.URL)} {
		_, err := c.Bearer("test").Post[string](t.Context(), "/", "private")
		var status *HTTPError
		if !errors.As(err, &status) || status.StatusCode != 307 || visits.Load() != 0 {
			t.Fatalf("forwarded request across ports: %v", err)
		}
	}
	if got, err := client.Bearer("test").Get[string](t.Context(), "/local"); err != nil || got != "Bearer test" {
		t.Fatal(got, err)
	}
	if got, err := allow.Get[string](t.Context(), "/"); err != nil || got != "other" {
		t.Fatal(got, err)
	}
	if _, err := client.Get[string](t.Context(), "/loop"); err == nil || !strings.Contains(err.Error(), "10 redirects") {
		t.Fatal(err)
	}
}

// TestRedirectTrace checks the final hop when a TLS connection is reused.
func TestRedirectTrace(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/end", 302)
			return
		}
		fmt.Fprint(w, "done")
	}))
	defer server.Close()
	var trace Trace
	got, err := New().Trace(&trace).Transport(server.Client().Transport).Get[string](t.Context(), server.URL)
	if err != nil || got != "done" || !trace.Reused || trace.TLS != 0 || trace.FirstByte <= 0 || trace.Total < trace.FirstByte {
		t.Fatalf("%q %+v %v", got, trace, err)
	}
}

// TestPathScope keeps substitutions away from the authority, query and fragment.
func TestPathScope(t *testing.T) {
	c := New().Path("id", "a&extra=b/c")
	for input, want := range map[string]string{
		"/{id}?q={id}#ref":               "/a&extra=b%2Fc?q={id}#ref",
		"https://{id}.test/{id}#ref{id}": "https://{id}.test/a&extra=b%2Fc#ref{id}",
		"https://{id}.test":              "https://{id}.test",
		"/%7Bid%7D/{id}":                 "/%7Bid%7D/a&extra=b%2Fc",
	} {
		if got, err := c.endpoint(input); err != nil || got != want {
			t.Errorf("%q: %q %v", input, got, err)
		}
	}
}

// TestMetadataReset checks sequential reuse after both transport and setup failures.
func TestMetadataReset(t *testing.T) {
	var meta ResponseMetadata
	var trace Trace
	client := New().CaptureResponse(&meta).Trace(&trace).Transport(benchmarkRoundTripper(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/fail" {
			return nil, io.ErrUnexpectedEOF
		}
		return &http.Response{StatusCode: 201, Header: http.Header{"X-Test": {"previous"}}, Body: http.NoBody}, nil
	}))
	const base = "https://example.test"
	if _, err := client.Get[string](t.Context(), base); err != nil || meta.StatusCode != 201 {
		t.Fatal(meta, err)
	}
	if _, err := client.Get[string](t.Context(), base+"/fail"); !errors.Is(err, io.ErrUnexpectedEOF) || meta.StatusCode != 0 || meta.Header != nil {
		t.Fatal(meta, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Get[string](ctx, base); !errors.Is(err, context.Canceled) || trace != (Trace{}) {
		t.Fatal(trace, err)
	}
}
