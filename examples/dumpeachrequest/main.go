//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// DumpEachRequest enables request-level dumps for each request on the client.

	// Example: dump each request as it is sent
	c := httpclient.New(httpclient.DumpEachRequest())
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
