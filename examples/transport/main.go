//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"net/http"
)

func main() {
	// Transport wraps the underlying transport with a custom RoundTripper.

	// Example: wrap transport
	c := httpclient.New(httpclient.Transport(http.RoundTripper(http.DefaultTransport)))
	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
