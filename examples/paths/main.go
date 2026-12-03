//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Paths sets multiple path parameters from a map.

	// Example: path parameters
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/anything/{org}/users/{id}", httpclient.Paths(map[string]any{
		"org": "goforj",
		"id":  7,
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   url => "https://httpbin.org/anything/goforj/users/7" #string
	// }
}
