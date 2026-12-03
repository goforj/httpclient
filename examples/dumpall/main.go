//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// DumpAll enables req's client-level dump output for all requests.

	// Example: dump every request and response
	c := httpclient.New(httpclient.DumpAll())
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
