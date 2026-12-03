package httpclient

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/imroc/req/v3"
)

// prepareRetry preserves req's hooks and request replay while replacing its uncancelable sleep.
func prepareRetry(request *req.Request, streaming bool) func() {
	policy := request.GetRetryOption()
	if policy == nil || policy.MaxRetries == 0 {
		return func() {}
	}

	interval := policy.GetRetryInterval
	conditions := policy.RetryConditions
	policy.GetRetryInterval = func(response *req.Response, attempt int) time.Duration {
		delay := 100 * time.Millisecond
		if interval != nil {
			delay = interval(response, attempt)
		}
		delay = max(delay, retryAfter(response, time.Now()))
		if streaming {
			closeResponseBody(response)
		}
		waitForRetry(request.Context(), delay)
		return 0
	}
	policy.RetryConditions = []req.RetryConditionFunc{func(response *req.Response, err error) bool {
		ctx := request.Context()
		if ctx.Err() != nil {
			return false
		}
		now := time.Now()
		if deadline, ok := ctx.Deadline(); ok && retryAfter(response, now) > deadline.Sub(now) {
			return false
		}
		if len(conditions) == 0 {
			return err != nil
		}
		for i := len(conditions) - 1; i >= 0; i-- {
			if conditions[i](response, err) {
				return true
			}
		}
		return false
	}}

	return func() {
		policy.GetRetryInterval = interval
		policy.RetryConditions = conditions
	}
}

// waitForRetry gives the request context control over time spent between attempts.
func waitForRetry(ctx context.Context, delay time.Duration) {
	if delay <= 0 {
		return
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// retryAfter reads rate limiting and overload hints without allowing a duration to overflow.
func retryAfter(response *req.Response, now time.Time) time.Duration {
	if response == nil || response.Response == nil ||
		(response.StatusCode != http.StatusTooManyRequests && response.StatusCode != http.StatusServiceUnavailable) {
		return 0
	}

	value := strings.TrimSpace(response.Header.Get("Retry-After"))
	seconds, err := strconv.ParseUint(value, 10, 64)
	if err == nil {
		if seconds > uint64(math.MaxInt64/int64(time.Second)) {
			return time.Duration(math.MaxInt64)
		}
		return time.Duration(seconds) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil || !date.After(now) {
		return 0
	}
	return date.Sub(now)
}

// closeResponseBody releases a streaming response that will not be returned to the caller.
func closeResponseBody(response *req.Response) {
	if response != nil && response.Response != nil && response.Body != nil {
		response.Body.Close()
		response.Body = nil
	}
}
