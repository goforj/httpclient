//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// Redirect sets the redirect policy for the client.

	// Example: disable redirects
	c := httpclient.New(httpclient.Redirect(req.NoRedirectPolicy()))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/redirect/1")
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
}
