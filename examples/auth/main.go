//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Auth sets the Authorization header using a scheme and token.

	// Example: custom auth scheme
	// Apply to all requests
	c := httpclient.New(httpclient.Auth("Token", "abc123"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Token abc123" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Auth("Token", "abc123"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Token abc123" #string
	//   }
	// }
}
