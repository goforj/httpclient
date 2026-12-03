//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Path sets a path parameter by name.

	// Example: path parameter
	type User struct {
		Name string `json:"name"`
	}

	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/anything/{id}", httpclient.Path("id", 42))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   url => "https://httpbin.org/anything/42" #string
	// }
}
