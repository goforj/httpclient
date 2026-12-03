//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Dump prints values using the bundled godump formatter.

	// Example: dump a response
	res, _ := httpclient.Get[map[string]any](httpclient.Default(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
