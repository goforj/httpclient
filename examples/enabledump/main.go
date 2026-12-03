//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// EnableDump enables req's request-level dump output.

	// Example: dump a single request
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/uuid", httpclient.EnableDump())
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
