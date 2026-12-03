//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Header sets a header on a request or client.

	// Example: apply a header
	// Apply to all requests
	c := httpclient.New(httpclient.Header("X-Trace", "1"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     X-Trace => "1" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Header("X-Trace", "1"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     X-Trace => "1" #string
	//   }
	// }
}
