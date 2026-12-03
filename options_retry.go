package httpclient

import (
	"time"

	"github.com/imroc/req/v3"
)

// RetryCount sets the maximum number of retries after the first attempt.
// It defaults to zero. With retries enabled, the default policy retries transport errors with a fixed 100ms delay.
// @group Retry
//
// Example: allow up to two retries
//
//	_ = httpclient.New(httpclient.RetryCount(2))
func RetryCount(count int) OptionBuilder {
	return OptionBuilder{}.RetryCount(count)
}

func (b OptionBuilder) RetryCount(count int) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryCount(count)
		},
		func(r *req.Request) {
			r.SetRetryCount(count)
		},
	))
}

// RetryFixedInterval sets the delay between retry attempts.
// @group Retry
//
// Example: wait 200ms between retries
//
//	_ = httpclient.New(httpclient.RetryCount(2).RetryFixedInterval(200*time.Millisecond))
func RetryFixedInterval(interval time.Duration) OptionBuilder {
	return OptionBuilder{}.RetryFixedInterval(interval)
}

func (b OptionBuilder) RetryFixedInterval(interval time.Duration) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryFixedInterval(interval)
		},
		func(r *req.Request) {
			r.SetRetryFixedInterval(interval)
		},
	))
}

// RetryBackoff sets a capped exponential backoff with jitter between retry attempts.
// @group Retry
//
// Example: configure backoff
//
//	_ = httpclient.New(httpclient.RetryCount(2).RetryBackoff(100*time.Millisecond, 2*time.Second))
func RetryBackoff(min, max time.Duration) OptionBuilder {
	return OptionBuilder{}.RetryBackoff(min, max)
}

func (b OptionBuilder) RetryBackoff(min, max time.Duration) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryBackoffInterval(min, max)
		},
		func(r *req.Request) {
			r.SetRetryBackoffInterval(min, max)
		},
	))
}

// RetryInterval sets a function that computes the delay before each retry.
// @group Retry
//
// Example: increase the delay with each retry
//
//	_ = httpclient.New(httpclient.RetryCount(2).RetryInterval(func(_ *req.Response, attempt int) time.Duration {
//		return time.Duration(attempt) * 100 * time.Millisecond
//	}))
func RetryInterval(fn req.GetRetryIntervalFunc) OptionBuilder {
	return OptionBuilder{}.RetryInterval(fn)
}

func (b OptionBuilder) RetryInterval(fn req.GetRetryIntervalFunc) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryInterval(fn)
		},
		func(r *req.Request) {
			r.SetRetryInterval(fn)
		},
	))
}

// RetryCondition replaces the default retry condition for a request.
// Set RetryCount to enable retries. A transport failure can leave the HTTP response absent.
// @group Retry
//
// Example: retry once after a 503 response
//
//	var transport httpclienttest.Transport
//	transport.Respond(http.MethodGet, "/orders/42",
//		httpclienttest.Response{StatusCode: http.StatusServiceUnavailable},
//		httpclienttest.Response{Body: []byte("shipped")},
//	)
//	client := httpclient.New(
//		httpclient.BaseURL("https://api.example.test"),
//		httpclient.Transport(&transport),
//		httpclient.RetryCount(1),
//		httpclient.RetryFixedInterval(0),
//		httpclient.RetryCondition(func(resp *req.Response, _ error) bool {
//			return resp != nil && resp.Response != nil && resp.StatusCode == http.StatusServiceUnavailable
//		}),
//	)
//	body, err := client.Get[string](context.Background(), "/orders/42")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Printf("%s after %d attempts\n", body, len(transport.Requests()))
//	// shipped after 2 attempts
func RetryCondition(condition req.RetryConditionFunc) OptionBuilder {
	return OptionBuilder{}.RetryCondition(condition)
}

func (b OptionBuilder) RetryCondition(condition req.RetryConditionFunc) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryCondition(condition)
		},
		func(r *req.Request) {
			r.SetRetryCondition(condition)
		},
	))
}

// RetryHook registers a callback that runs before each retry attempt.
// @group Retry
//
// Example: log the error before a retry
//
//	_ = httpclient.New(httpclient.RetryCount(2).RetryHook(func(_ *req.Response, err error) {
//		fmt.Printf("retrying after %v\n", err)
//	}))
func RetryHook(hook req.RetryHookFunc) OptionBuilder {
	return OptionBuilder{}.RetryHook(hook)
}

func (b OptionBuilder) RetryHook(hook req.RetryHookFunc) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonRetryHook(hook)
		},
		func(r *req.Request) {
			r.SetRetryHook(hook)
		},
	))
}

// Retry applies a custom retry configuration to the client.
// Defaults remain in effect unless the callback modifies them.
// @group Retry (Client)
//
// Applies only to client configuration.
// Example: configure client retry
//
//	_ = httpclient.New(httpclient.Retry(func(rc *req.Client) {
//		rc.SetCommonRetryCount(2)
//	}))
func Retry(fn func(*req.Client)) OptionBuilder {
	return OptionBuilder{}.Retry(fn)
}

func (b OptionBuilder) Retry(fn func(*req.Client)) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		if fn == nil {
			return
		}
		fn(c.req)
	}))
}
