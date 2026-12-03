//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// ErrorMapper sets a custom error mapper for non-2xx responses.

	// Example: map error responses
	c := httpclient.New(httpclient.ErrorMapper(func(resp *req.Response) error {
		return fmt.Errorf("status %d", resp.StatusCode)
	}))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/status/500")
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
}
