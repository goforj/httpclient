package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"goforj.dev/httpclient/httpclienttest"
)

// TestRequestOptions verifies common options work together without escaping the base URL.
func TestRequestOptions(t *testing.T) {
	var tr httpclienttest.Transport
	const path = "/v1/users/a%2Fb?page=2&tag=a&tag=b"
	tr.Respond("POST", path, httpclienttest.Response{Body: []byte(`{"ok":true}`)})
	client := New().BaseURL("https://example.test/v1/").Transport(&tr).Bearer("default")
	data, err := client.Path("id", "a/b").
		Query("tag", "a").Query("tag", "b").
		Bearer("override").
		Post[map[string]bool](t.Context(), "/users/{id}?page=2", map[string]int{"count": 3})
	if err != nil || !data["ok"] {
		t.Fatalf("response %v, err %v", data, err)
	}
	got := tr.Requests()[0]
	if string(got.Body) != `{"count":3}` || got.Header.Get("Content-Type") != "application/json" || got.Header.Get("Authorization") != "Bearer override" {
		t.Fatalf("request %#v", got)
	}
	for _, target := range []string{"//other.test", "https://other.test", "/%xx"} {
		if _, err := client.Get[string](t.Context(), target); err == nil {
			t.Fatalf("accepted %q", target)
		}
	}
	if len(tr.Requests()) != 1 {
		t.Fatal("sent an invalid request")
	}
}

// TestBodyEncoding checks explicit encoding, streams and custom media types.
func TestBodyEncoding(t *testing.T) {
	for _, tc := range []struct {
		client      *Client
		want, media string
	}{
		{New().JSON("a"), `"a"`, "application/json"},
		{New().JSON(nil), "null", "application/json"},
		{New().Body([]byte("raw")), "raw", ""},
		{New().Body(strings.NewReader("stream")), "stream", ""},
		{New().Form(map[string]string{"a": "b c"}), "a=b+c", "application/x-www-form-urlencoded"},
	} {
		var tr httpclienttest.Transport
		tr.Respond("POST", "/", httpclienttest.Response{StatusCode: 204})
		out, err := tc.client.Transport(&tr).Post[[]int](t.Context(), "https://example.test/", nil)
		if err != nil || out == nil || len(out) != 0 {
			t.Fatalf("empty response %v %v", out, err)
		}
		got := tr.Requests()[0]
		if string(got.Body) != tc.want || got.Header.Get("Content-Type") != tc.media {
			t.Fatalf("request %#v", got)
		}
	}
}

// TestHTTPErrorAndMetadata checks status, header ownership and bounded error bodies.
func TestHTTPErrorAndMetadata(t *testing.T) {
	var tr httpclienttest.Transport
	tr.Respond("GET", "/", httpclienttest.Response{StatusCode: 422, Body: make([]byte, 100000), Header: http.Header{"Etag": {"first"}}}, httpclienttest.Response{Body: []byte("{")})
	c := New().Transport(&tr)
	var meta ResponseMetadata
	_, err := c.CaptureResponse(&meta).Get[map[string]int](t.Context(), "https://example.test/")
	var failure *HTTPError
	if !errors.As(err, &failure) || failure.StatusCode != 422 || !failure.Truncated || len(failure.Body) != 65536 || meta.StatusCode != 422 {
		t.Fatalf("unexpected failure %v", err)
	}
	meta.Header.Set("ETag", "changed")
	if failure.Header.Get("ETag") != "first" {
		t.Fatal("metadata shares headers")
	}
	if _, err = c.CaptureResponse(&meta).Get[map[string]int](t.Context(), "https://example.test/"); err == nil || meta.StatusCode != 200 {
		t.Fatalf("invalid JSON %v, status %d", err, meta.StatusCode)
	}
}

// TestRetryReplay ensures a retry starts with a fresh stream and a single set of cookies.
func TestRetryReplay(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil || string(b) != "payload" {
			t.Errorf("read %q: %v", b, err)
		}
		if len(r.Cookies()) == 1 {
			http.SetCookie(w, &http.Cookie{Name: "second", Value: "2"})
			w.WriteHeader(503)
			return
		}
		if len(r.Cookies()) != 2 {
			t.Errorf("duplicate cookies %v", r.Cookies())
		}
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	base, _ := url.Parse(srv.URL)
	jar.SetCookies(base, []*http.Cookie{{Name: "first", Value: "1"}})
	c := New().CookieJar(jar).RetryCount(1).RetryFixedInterval(0).RetryCondition(func(resp *http.Response, err error) bool { return err == nil && resp.StatusCode == 503 })
	got, err := c.Post[string](t.Context(), srv.URL, "payload")
	if err != nil || got != "ok" {
		t.Fatalf("%q %v", got, err)
	}
}

// TestRetrySafety avoids repeating writes or replaying an exhausted stream.
func TestRetrySafety(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "POST"} {
		var tr httpclienttest.Transport
		tr.Respond(method, "/", httpclienttest.Response{Err: io.ErrUnexpectedEOF}, httpclienttest.Response{})
		c := New().Transport(&tr).RetryCount(1).RetryFixedInterval(0)

		if method == "PUT" {
			c = c.Body(io.LimitReader(strings.NewReader("data"), 4))
		}
		resp, err := c.Send(t.Context(), method, "https://example.test/")
		if method == "GET" {
			if err != nil || len(tr.Requests()) != 2 {
				t.Fatalf("GET retry %v", err)
			}
			resp.Body.Close()
		} else if !errors.Is(err, io.ErrUnexpectedEOF) || len(tr.Requests()) != 1 {
			t.Errorf("unsafe %s retry, err %v", method, err)
		}
	}
}

// TestRetryCancellation ensures long Retry-After hints respect the caller's budget.
func TestRetryCancellation(t *testing.T) {
	var tr httpclienttest.Transport
	tr.Respond("GET", "/", httpclienttest.Response{StatusCode: 429, Header: http.Header{"Retry-After": {"5"}}}, httpclienttest.Response{StatusCode: 503})
	c := New().Transport(&tr).RetryCount(1).RetryCondition(func(*http.Response, error) bool { return true })
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	resp, err := c.Send(ctx, "GET", "https://example.test/")
	if err != nil || resp.StatusCode != 429 {
		t.Fatalf("last response missing: %v", err)
	}
	resp.Body.Close()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	_, err = c.RetryCondition(func(*http.Response, error) bool { stop(); return true }).Send(ctx, "GET", "https://example.test/")
	if !errors.Is(err, context.Canceled) || len(tr.Requests()) != 2 {
		t.Fatalf("cancelled retry %v", err)
	}
}

// TestConcurrentDefaults checks that overrides never leak between goroutines.
func TestConcurrentDefaults(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Header.Get("Authorization")) }))
	defer srv.Close()
	c := New().BaseURL(srv.URL).Bearer("base")
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			token := fmt.Sprint(i)
			out, err := c.Bearer(token).Get[string](t.Context(), "/")
			if err != nil || out != "Bearer "+token {
				t.Errorf("auth %q, %v", out, err)
			}
		})
	}
	wg.Wait()
	if got, err := c.Get[string](t.Context(), "/"); err != nil || got != "Bearer base" {
		t.Fatalf("default %q %v", got, err)
	}
}

// TestRedirectControl keeps the original redirect response available to streaming callers.
func TestRedirectControl(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.UserAgent() != "probe" || r.Header.Get("X-Mode") != "before" || r.Header.Get("X-Source") != "client" {
			t.Error("request defaults or hook missing")
		}
		http.Redirect(w, r, "/destination", 302)
	}))
	defer server.Close()
	headers := map[string]string{"X-Source": "client"}
	c := New().UserAgent("probe").Headers(headers).Before(func(r *http.Request) { r.Header.Set("X-Mode", "before") })
	headers["X-Source"] = "mutated"
	resp, err := c.Redirect(func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }).Send(t.Context(), "GET", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 302 || resp.Header.Get("Location") != "/destination" {
		t.Fatalf("redirect: %v", resp)
	}
}

// TestInvalidInputs verifies request setup errors never reach the transport.
func TestInvalidInputs(t *testing.T) {
	var tr httpclienttest.Transport
	c := New().Transport(&tr)
	for _, tc := range []struct {
		target string
		client *Client
	}{
		{"/x", c.BaseURL("http://%")},
		{"/x", c.BaseURL("https://example.test/api?key=value")},
		{"http://%", c.Query("id", "2")},
		{"http://%", c},
		{"https://example.test/", c.JSON(make(chan int))},
	} {
		if _, err := tc.client.Send(t.Context(), "POST", tc.target); err == nil {
			t.Errorf("accepted %s", tc.target)
		}
	}
	if len(tr.Requests()) != 0 {
		t.Fatal("transport received an invalid request")
	}

}

// TestRetryLimits exercises long server hints without sleeping.
func TestRetryLimits(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	resp := &http.Response{StatusCode: 503, Header: make(http.Header)}
	for hint, want := range map[string]time.Duration{
		now.Add(2 * time.Minute).UTC().Format(http.TimeFormat): 2 * time.Minute,
		"18446744073709551615":                                 time.Duration(1<<63 - 1),
		"invalid":                                              0,
	} {
		resp.Header.Set("Retry-After", hint)
		if got := retryAfter(resp, now); got != want {
			t.Errorf("%q: got %s, want %s", hint, got, want)
		}
	}
	r := New().RetryBackoff(100*time.Millisecond, 350*time.Millisecond)
	for i, want := range []time.Duration{100, 200, 350, 350} {
		if got, _ := r.delay(i); got != want*time.Millisecond {
			t.Errorf("delay %d: %v", i, got)
		}
	}
}

// TestResponseReadErrors ensures neither a status nor a partial JSON value masks a failed read.
func TestResponseReadErrors(t *testing.T) {
	for _, status := range []int{200, 503} {
		c := New().Transport(benchmarkRoundTripper(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(io.MultiReader(strings.NewReader("abc"), errorReader{}))}, nil
		}))
		if _, err := c.Get[string](nil, "https://example.test"); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%d: %v", status, err)
		}
	}
}

type errorReader struct{}

// Read simulates a stream ending before its declared length.
func (errorReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// TestReplayFailure surfaces a failed body reset instead of retrying without a payload.
func TestReplayFailure(t *testing.T) {
	var tr httpclienttest.Transport
	tr.Respond("PUT", "/", httpclienttest.Response{Err: io.ErrUnexpectedEOF})
	c := New().Transport(&tr).RetryCount(1).RetryFixedInterval(0)
	_, err := c.Before(func(r *http.Request) {
		r.GetBody = func() (io.ReadCloser, error) { return nil, io.ErrClosedPipe }
	}).Put[string](t.Context(), "https://example.test/", "data")
	if !errors.Is(err, io.ErrClosedPipe) || len(tr.Requests()) != 1 {
		t.Fatalf("replay error: %v", err)
	}
}

// TestClientBranches verifies that a parent and two derived clients keep independent request state.
func TestClientBranches(t *testing.T) {
	var tr httpclienttest.Transport
	base := Default().BaseURL("https://example.test/v1").Transport(&tr).
		Bearer("base").Query("scope", "all").Path("id", 0).Header("X-Team", "core").
		Before(func(r *http.Request) { r.Header.Add("X-Trace", "root") })
	var leftMeta, rightMeta ResponseMetadata
	left := base.Path("id", 1).Bearer("left").Query("q", "a b").Body("first").
		Before(func(r *http.Request) { r.Header.Add("X-Trace", "one") }).CaptureResponse(&leftMeta)
	right := base.Path("id", 2).Headers(map[string]string{"X-Team": "other"}).Query("q", "&").Body("second").
		Before(func(r *http.Request) { r.Header.Add("X-Trace", "two") }).CaptureResponse(&rightMeta)
	for i, tc := range []struct {
		client                              *Client
		path, url, token, team, trace, body string
	}{
		{left, "/{id}", "/v1/1?scope=all&q=a+b", "left", "core", "root,one", "first"},
		{right, "/{id}", "/v1/2?scope=all&q=%26", "base", "other", "root,two", "second"},
		{base, "/{id}", "/v1/0?scope=all", "base", "core", "root", ""},
	} {
		tr.Respond("POST", tc.url, httpclienttest.Response{StatusCode: 200 + i})
		if _, err := tc.client.Post[string](t.Context(), tc.path, nil); err != nil {
			t.Fatal(err)
		}
		got := tr.Requests()[i]
		if got.Header.Get("Authorization") != "Bearer "+tc.token || got.Header.Get("X-Team") != tc.team || strings.Join(got.Header.Values("X-Trace"), ",") != tc.trace || string(got.Body) != tc.body {
			t.Fatalf("branch %d sent %#v", i, got)
		}
	}
	if leftMeta.StatusCode != 200 || rightMeta.StatusCode != 201 {
		t.Fatalf("response destinations crossed: %d %d", leftMeta.StatusCode, rightMeta.StatusCode)
	}
}
