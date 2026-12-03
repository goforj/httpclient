//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Queries sets query parameters from a map.

	// Example: add query params
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Queries(map[string]string{
		"q":  "search",
		"ok": "1",
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   args => #map[string]interface {} {
	//     ok => "1" #string
	//     q => "search" #string
	//   }
	// }
}
