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
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/headers")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Basic dXNlcjpwYXNz" #string
	//   }
	// }

	// Apply to a single request
	res, _ = c.Get[map[string]any](context.Background(), "https://httpbin.org/headers", httpclient.Basic("user", "pass"))
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     Authorization => "Basic dXNlcjpwYXNz" #string
	//   }
	// }
}
