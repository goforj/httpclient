//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// TraceAll enables req's client-level trace output for all requests.

	// Example: trace all requests
	c := httpclient.New(httpclient.TraceAll())
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
