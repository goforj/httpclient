//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// DumpAll enables req's client-level dump output for all requests.

	// Example: dump every request and response
	c := httpclient.New(httpclient.DumpAll())
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
