//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// DumpEachRequest enables request-level dumps for each request on the client.

	// Example: dump each request as it is sent
	c := httpclient.New(httpclient.DumpEachRequest())
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
