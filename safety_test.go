package httpclient

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"goforj.dev/httpclient/httpclienttest"
)

// TestUploadCancellation checks that an idle source cannot hold a transport past its deadline.
func TestUploadCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.Copy(io.Discard, r.Body) }))
	defer server.Close()
	for _, tc := range []struct {
		name    string
		client  *Client
		timeout time.Duration
	}{
		{"plain context", New(), 100 * time.Millisecond},
		{"gzip context", New().Gzip(), 100 * time.Millisecond},
		{"gzip client timeout", New().Gzip().Timeout(100 * time.Millisecond), 5 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), tc.timeout)
			defer cancel()
			reader, writer := io.Pipe()
			defer writer.Close()
			done := make(chan error, 1)
			go func() { _, err := tc.client.Post[string](ctx, server.URL, reader); done <- err }()
			select {
			case err := <-done:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatal(err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("upload blocked after deadline")
			}
		})
	}
}

// TestHookReplay ensures replacement bodies can never replay the original payload.
func TestHookReplay(t *testing.T) {
	for _, tc := range []struct {
		name            string
		replace, replay bool
		want            string
		count           int
	}{
		{"header", false, false, "original", 2},
		{"one-shot", true, false, "changed", 1},
		{"explicit replay", true, true, "changed", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var tr httpclienttest.Transport
			tr.Respond("PUT", "/", httpclienttest.Response{StatusCode: 503}, httpclienttest.Response{})
			client := New().Transport(&tr).RetryCount(1).RetryFixedInterval(0).
				RetryCondition(func(resp *http.Response, err error) bool { return err == nil && resp.StatusCode == 503 }).
				Before(func(req *http.Request) {
					if tc.replace {
						req.Body.Close()
						req.Body = io.NopCloser(strings.NewReader("changed"))
						if tc.replay {
							req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("changed")), nil }
						}
					}
				}).Before(func(req *http.Request) { req.Header.Set("X-Test", "set") })
			_, err := client.Put[string](t.Context(), "https://example.test/", "original")
			calls := tr.Requests()
			if len(calls) != tc.count || (err == nil) != (tc.count == 2) {
				t.Fatalf("calls %v, err %v", calls, err)
			}
			for _, call := range calls {
				if string(call.Body) != tc.want || call.Header.Get("X-Test") != "set" {
					t.Fatal(call)
				}
			}
		})
	}
}

// TestDotParameters ensures path expansion cannot create routing instructions.
func TestDotParameters(t *testing.T) {
	var tr httpclienttest.Transport
	client := New().BaseURL("https://example.test/api").Transport(&tr)
	for _, value := range []string{".", ".."} {
		if _, err := client.Path("id", value).Get[string](t.Context(), "/{id}/items"); err == nil {
			t.Fatal(value)
		}
	}
	if len(tr.Requests()) != 0 {
		t.Fatal("dot segment reached transport")
	}
	if got, err := client.Path("id", "x.y").endpoint("/{id}/items"); err != nil || got != "https://example.test/api/x.y/items" {
		t.Fatal(got, err)
	}
}

// TestRetryAfterCeiling returns the readable last response when the server asks for too long a wait.
func TestRetryAfterCeiling(t *testing.T) {
	for _, tc := range []struct {
		client *Client
		hint   string
	}{
		{New(), "3600"},
		{New(), "18446744073709551616"},
		{New().RetryFixedInterval(0), "11"},
		{New().RetryBackoff(0, time.Millisecond), "1"},
	} {
		var tr httpclienttest.Transport
		tr.Respond("GET", "/", httpclienttest.Response{StatusCode: 429, Header: http.Header{"Retry-After": {tc.hint}}, Body: []byte("slow down")})
		client := tc.client.Transport(&tr).RetryCount(1).RetryCondition(func(*http.Response, error) bool { return true })
		ctx, cancel := context.WithCancel(t.Context())
		timer := time.AfterFunc(500*time.Millisecond, cancel)
		_, err := client.Get[string](ctx, "https://example.test/")
		timer.Stop()
		cancel()
		var status *HTTPError
		if !errors.As(err, &status) || status.StatusCode != 429 || string(status.Body) != "slow down" || len(tr.Requests()) != 1 {
			t.Fatal(err)
		}
	}
}

// TestHookRedirect checks net/http's own replay path independently of the retry policy.
func TestHookRedirect(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || string(data) != "replacement" {
			t.Errorf("unexpected payload %q, %v", data, err)
		}
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/next", http.StatusTemporaryRedirect)
			return
		}
		io.WriteString(w, "done")
	}))
	defer server.Close()
	for _, replay := range []bool{false, true} {
		client := New().Before(func(req *http.Request) {
			req.Body.Close()
			req.Body = io.NopCloser(strings.NewReader("replacement"))
			if replay {
				req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("replacement")), nil }
			}
		})
		got, err := client.Put[string](t.Context(), server.URL, "old")
		if replay {
			if got != "done" || err != nil {
				t.Fatal(got, err)
			}
		} else {
			var status *HTTPError
			if !errors.As(err, &status) || status.StatusCode != http.StatusTemporaryRedirect {
				t.Fatal(err)
			}
		}
	}
}
