//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// RetryHook registers a retry hook for a request.
	// Runs before each retry attempt; no hooks are configured by default.

	// Example: hook on retry
	// Apply to all requests
	c := httpclient.New(httpclient.RetryHook(func(_ *req.Response, _ error) {}))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.RetryHook(func(_ *req.Response, _ error) {}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
