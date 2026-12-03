//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
	"time"
)

func main() {
	// RetryInterval sets a custom retry interval function for a request.
	// Overrides the req default interval (fixed 100ms).

	// Example: custom retry interval
	// Apply to all requests
	c := httpclient.New(httpclient.RetryInterval(func(_ *req.Response, attempt int) time.Duration {
		return time.Duration(attempt) * 100 * time.Millisecond
	}))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.RetryInterval(func(_ *req.Response, attempt int) time.Duration {
		return time.Duration(attempt) * 100 * time.Millisecond
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
