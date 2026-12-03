//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Form sets form data for the request.

	// Example: submit a form
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.Form(map[string]string{
		"name": "alice",
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   form => #map[string]interface {} {
	//     name => "alice" #string
	//   }
	// }
}
