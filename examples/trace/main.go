//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Trace enables req's request-level trace output.

	// Example: trace a single request
	c := httpclient.New()
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid", httpclient.Trace())
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
