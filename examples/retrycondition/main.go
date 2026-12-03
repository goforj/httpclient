//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// RetryCondition sets the retry condition for a request.
	// Overrides the default behavior (retry only when a request error occurs).

	// Example: retry on 503
	// Apply to all requests
	c := httpclient.New(httpclient.RetryCondition(func(resp *req.Response, _ error) bool {
		return resp != nil && resp.StatusCode == 503
	}))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/status/503")
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/status/503", httpclient.RetryCondition(func(resp *req.Response, _ error) bool {
		return resp != nil && resp.StatusCode == 503
	}))
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
}
