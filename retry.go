package httpclient

import (
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// defaultRetryCeiling limits waits requested by a server without an explicit backoff policy.
const defaultRetryCeiling = 10 * time.Second

// RetryCount permits additional attempts for transport failures on idempotent requests.
// For retryable responses, a Retry-After above ten seconds stops retries unless
// RetryBackoff sets another ceiling or RetryFixedInterval specifies a longer wait.
// @group Retries
func (c Client) RetryCount(n int) *Client {
	c.retries = n
	return &c
}

// RetryFixedInterval sets the minimum delay between attempts.
// @group Retries
func (c Client) RetryFixedInterval(d time.Duration) *Client {
	c.delay = func(int) (time.Duration, time.Duration) { return d, max(d, defaultRetryCeiling) }
	return &c
}

// RetryBackoff doubles the delay after each retry up to the supplied maximum.
// @group Retries
func (c Client) RetryBackoff(initial, ceiling time.Duration) *Client {
	ceiling = max(ceiling, 0)
	c.delay = func(n int) (time.Duration, time.Duration) {
		d := max(initial, 0)
		for ; n > 0 && d > 0 && d < ceiling; n-- {
			d += min(d, ceiling-d)
		}
		return min(d, ceiling), ceiling
	}
	return &c
}

// RetryCondition replaces the transport-error policy, including for non-idempotent methods.
// A response can be nil on transport failures. One-shot bodies are never replayed.
// @group Retries
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders/42",
//	    httpclienttest.Response{StatusCode: http.StatusServiceUnavailable},
//	    httpclienttest.Response{Body: []byte("shipped")},
//	)
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	order, err := client.RetryCount(1).RetryCondition(func(resp *http.Response, err error) bool {
//	    return err == nil && resp.StatusCode == http.StatusServiceUnavailable
//	}).Get[string](context.Background(), "/orders/42")
//	if err != nil { log.Fatal(err) }
//	fmt.Printf("%s after %d attempts\n", order, len(transport.Requests()))
//	// shipped after 2 attempts
func (c Client) RetryCondition(fn func(*http.Response, error) bool) *Client {
	c.retryIf = fn
	return &c
}

// execute closes discarded responses before waiting and never consumes the final stream.
func (c *Client) execute(req *http.Request) (*http.Response, error) {
	if c.retries <= 0 || (req.Body != nil && req.GetBody == nil) {
		return c.attempt(req)
	}
	// The cookie jar mutates the request. Each attempt needs the original headers.
	original := req
	ctx := original.Context()
	for attempt := 0; ; attempt++ {
		req = original.Clone(ctx)
		if attempt > 0 && original.GetBody != nil {
			body, err := original.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
		resp, err := c.attempt(req)
		if attempt >= c.retries || ctx.Err() != nil || !c.shouldRetry(req, resp, err) {
			return resp, err
		}
		delay, ceiling := 100*time.Millisecond, defaultRetryCeiling
		if c.delay != nil {
			delay, ceiling = c.delay(attempt)
		}
		// Never retry earlier than requested or let a peer extend the wait indefinitely.
		hint := retryAfter(resp, time.Now())
		if hint > ceiling {
			return resp, err
		}
		delay = max(delay, hint)
		if deadline, ok := ctx.Deadline(); ok && delay >= time.Until(deadline) {
			return resp, err
		}
		if resp != nil {
			resp.Body.Close()
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

// shouldRetry requires explicit consent before repeating a potentially mutating request.
func (c *Client) shouldRetry(req *http.Request, resp *http.Response, err error) bool {
	if c.retryIf != nil {
		return c.retryIf(resp, err)
	}
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return err != nil && resp == nil
	}
	return false
}

// retryAfter reads rate limiting and overload hints without allowing a duration to overflow.
func retryAfter(response *http.Response, now time.Time) time.Duration {
	if response == nil ||
		(response.StatusCode != http.StatusTooManyRequests && response.StatusCode != http.StatusServiceUnavailable) {
		return 0
	}

	value := strings.TrimSpace(response.Header.Get("Retry-After"))
	seconds, err := strconv.ParseUint(value, 10, 64)
	// ParseUint saturates on overflow. A valid but enormous hint still forbids an early retry.
	if seconds > uint64(math.MaxInt64/int64(time.Second)) {
		return time.Duration(math.MaxInt64)
	}
	if err == nil {
		return time.Duration(seconds) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil || !date.After(now) {
		return 0
	}
	return date.Sub(now)
}
