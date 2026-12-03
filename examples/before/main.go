//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// Before runs a hook before the request is sent.

	// Example: mutate req.Request
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Before(func(r *req.Request) {
		r.EnableDump()
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   url => "https://httpbin.org/get" #string
	// }
}
