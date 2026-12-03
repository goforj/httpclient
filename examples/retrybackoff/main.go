//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"time"
)

func main() {
	// RetryBackoff sets a capped exponential backoff retry interval for a request.
	// Overrides the req default interval (fixed 100ms) with jittered backoff.

	// Example: retry backoff
	// Apply to all requests
	c := httpclient.New(httpclient.RetryBackoff(100*time.Millisecond, 2*time.Second))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.RetryBackoff(100*time.Millisecond, 2*time.Second))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
