//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Basic sets HTTP basic authentication headers.

	// Example: basic auth
	// Apply to all requests
	c := httpclient.New(httpclient.Basic("user", "pass"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Basic dXNlcjpwYXNz" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Basic("user", "pass"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Basic dXNlcjpwYXNz" #string
	//   }
	// }
}
