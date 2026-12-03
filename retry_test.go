package httpclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/imroc/req/v3"
)

// TestRetryWaitCancellation verifies that canceling an active wait stops the request and further attempts.
func TestRetryWaitCancellation(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(context.Context, *Client, string) error
	}{
		{"typed", func(ctx context.Context, c *Client, url string) error {
			_, err := c.Get[string](ctx, url)
			return err
		}},
		{"send", func(ctx context.Context, c *Client, url string) error {
			_, err := c.Send(ctx, http.MethodGet, url)
			return err
		}},
		{"do", func(ctx context.Context, c *Client, url string) error {
			r := c.Req().R()
			r.Method = http.MethodGet
			r.SetURL(url)
			_, _, err := Do[string](ctx, r)
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var attempts atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts.Add(1)
				w.WriteHeader(http.StatusServiceUnavailable)
			}))
			t.Cleanup(server.Close)

			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			waiting := make(chan struct{})
			client := New(RetryCount(1).
				RetryCondition(func(r *req.Response, err error) bool {
					return err == nil && r.StatusCode == http.StatusServiceUnavailable
				}).
				RetryInterval(func(*req.Response, int) time.Duration {
					close(waiting)
					return 30 * time.Second
				}))
			finished := make(chan error, 1)
			go func() { finished <- test.run(ctx, client, server.URL) }()

			select {
			case <-waiting:
			case err := <-finished:
				t.Fatalf("finished before retry delay: %v", err)
			case <-time.After(5 * time.Second):
				t.Fatal("request did not enter the retry delay")
			}
			cancel()
			select {
			case err := <-finished:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("request error = %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("request did not stop waiting when canceled")
			}
			if got := attempts.Load(); got != 1 {
				t.Fatalf("attempts = %d, want 1", got)
			}
		})
	}
}

// TestRetryAfterBeyondDeadline verifies that a server-directed delay can leave the last response intact.
func TestRetryAfterBeyondDeadline(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	retry := RetryCount(2).RetryFixedInterval(0).
		RetryCondition(func(r *req.Response, err error) bool { return err == nil && r.StatusCode == http.StatusTooManyRequests })
	_, err := New(retry).Get[string](ctx, server.URL)
	httpErr, ok := errors.AsType[*HTTPError](err)
	if !ok || httpErr.StatusCode != http.StatusTooManyRequests || attempts.Load() != 1 {
		t.Fatalf("attempts = %d, error = %v", attempts.Load(), err)
	}
}

// TestRetryAfter verifies the supported Retry-After formats and status codes.
func TestRetryAfter(t *testing.T) {
	now := time.Date(2026, time.December, 2, 18, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		status int
		header string
		want   time.Duration
	}{
		{http.StatusTooManyRequests, " 3 ", 3 * time.Second},
		{http.StatusServiceUnavailable, now.Add(time.Second).Format(http.TimeFormat), time.Second},
		{http.StatusServiceUnavailable, now.Add(-time.Second).Format(http.TimeFormat), 0},
		{http.StatusServiceUnavailable, "soon", 0},
		{http.StatusServiceUnavailable, "18446744073709551615", time.Duration(1<<63 - 1)},
		{http.StatusOK, "5", 0},
	} {
		t.Run(fmt.Sprintf("%d_%s", test.status, test.header), func(t *testing.T) {
			response := &req.Response{Response: &http.Response{
				StatusCode: test.status,
				Header:     http.Header{"Retry-After": {test.header}},
			}}
			if got := retryAfter(response, now); got != test.want {
				t.Fatalf("retryAfter = %v, want %v", got, test.want)
			}
		})
	}
}

// TestRetryConditions checks a default transport retry and a declined status retry.
func TestRetryConditions(t *testing.T) {
	const target = "http://example.test/retry"
	temporary := errors.New("temporary failure")
	for _, test := range []struct {
		name      string
		option    Option
		failFirst bool
		wantCount int
	}{
		{"transport", RetryCount(1).RetryFixedInterval(0), true, 2},
		{"condition declines", RetryCount(1).RetryCondition(func(*req.Response, error) bool { return false }), false, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			attempts := 0
			transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
				attempts++
				if attempts == 1 && test.failFirst {
					return nil, temporary
				}
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: request}, nil
			})
			_, err := New(Transport(transport), test.option).Get[string](t.Context(), target)
			if err != nil || attempts != test.wantCount {
				t.Fatalf("attempts = %d, err = %v", attempts, err)
			}
		})
	}
}

// TestDoCanceledBeforeRequest verifies the raw entry point rejects a canceled caller context.
func TestDoCanceledBeforeRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := Do[string](ctx, req.C().R()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Do error = %v", err)
	}
}

// TestRetryConditionCanceled verifies the retry guard rejects a deadline error after cancellation.
func TestRetryConditionCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	request := req.C().R().SetContext(ctx).SetRetryCount(1)
	restore := prepareRetry(request, false)
	defer restore()
	cancel()
	if request.GetRetryOption().RetryConditions[0](nil, context.DeadlineExceeded) {
		t.Fatal("expected retry to stop when the context ended")
	}
}
