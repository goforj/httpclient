//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// BaseURL sets a base URL on the client.

	// Example: client base URL
	c := httpclient.New(httpclient.BaseURL("https://httpbin.org"))
	res, _ := httpclient.Get[map[string]any](c, "/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
