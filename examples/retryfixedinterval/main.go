//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"time"
)

func main() {
	// RetryFixedInterval sets a fixed retry interval for a request.
	// Overrides the req default interval (fixed 100ms).

	// Example: retry interval
	// Apply to all requests
	c := httpclient.New(httpclient.RetryFixedInterval(200 * time.Millisecond))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.RetryFixedInterval(200*time.Millisecond))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
