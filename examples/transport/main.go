//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"net/http"
)

func main() {
	// Transport wraps the underlying transport with a custom RoundTripper.

	// Example: wrap transport
	c := httpclient.New(httpclient.Transport(http.RoundTripper(http.DefaultTransport)))
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
