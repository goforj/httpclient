//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Headers sets multiple headers on a request or client.

	// Example: apply headers
	// Apply to all requests
	c := httpclient.New(httpclient.Headers(map[string]string{
		"X-Trace": "1",
		"Accept":  "application/json",
	}))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Accept => "application/json" #string
	//     X-Trace => "1" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Headers(map[string]string{
		"X-Trace": "1",
		"Accept":  "application/json",
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Accept => "application/json" #string
	//     X-Trace => "1" #string
	//   }
	// }
}
