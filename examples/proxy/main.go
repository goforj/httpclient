//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Proxy sets a proxy URL for the client.

	// Example: set proxy URL
	c := httpclient.New(httpclient.Proxy("http://localhost:8080"))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get")
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
}
