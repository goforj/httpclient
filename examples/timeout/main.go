//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"time"
)

func main() {
	// Timeout sets the timeout for each HTTP attempt, including reading the response body.

	// Example: timeout
	// Apply to all requests
	c := httpclient.New(httpclient.Timeout(2 * time.Second))
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/delay/2")
	httpclient.Dump(res)
	// map[string]interface {}(nil)

	// Apply to a single request
	res, _ = c.Get[map[string]any](context.Background(), "https://httpbin.org/delay/2", httpclient.Timeout(2*time.Second))
	httpclient.Dump(res)
	// map[string]interface {}(nil)
}
