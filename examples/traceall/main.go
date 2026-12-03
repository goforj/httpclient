//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TraceAll enables req's client-level trace output for all requests.

	// Example: trace all requests
	c := httpclient.New(httpclient.TraceAll())
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
