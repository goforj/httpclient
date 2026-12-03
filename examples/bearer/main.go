//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Bearer sets the Authorization header with a bearer token.

	// Example: bearer auth
	// Apply to all requests
	c := httpclient.New(httpclient.Bearer("token"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Bearer token" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Bearer("token"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Bearer token" #string
	//   }
	// }
}
