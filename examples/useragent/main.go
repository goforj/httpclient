//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// UserAgent sets the User-Agent header on a request or client.

	// Example: set a User-Agent
	// Apply to all requests
	c := httpclient.New(httpclient.UserAgent("my-app/1.0"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     User-Agent => "my-app/1.0" #string
	//   }
	// }

	// Apply to a single request
	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.UserAgent("my-app/1.0"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     User-Agent => "my-app/1.0" #string
	//   }
	// }
}
