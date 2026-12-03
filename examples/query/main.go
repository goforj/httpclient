//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Query adds query parameters as key/value pairs.

	// Example: add query params
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Query("q", "search"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   args => #map[string]interface {} {
	//     q => "search" #string
	//   }
	// }
}
