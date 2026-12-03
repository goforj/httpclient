//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// RetryCount enables retry for a request and sets the maximum retry count.
	// Default behavior from req: retries are disabled (count = 0). When enabled,
	// retries happen only on request errors unless RetryCondition is set, and the
	// default interval is a fixed 100ms between attempts.

	// Example: retry count
	// Apply to all requests
	c := httpclient.New(httpclient.RetryCount(2))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.RetryCount(2))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
