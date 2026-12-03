//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"net/http"
)

func main() {
	// ProxyFunc sets a proxy function for the client.

	// Example: set proxy function
	c := httpclient.New(httpclient.ProxyFunc(http.ProxyFromEnvironment))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
