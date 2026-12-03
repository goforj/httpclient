//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// DumpToFile enables req's request-level dump output to a file path.

	// Example: dump to a file
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.DumpToFile("httpclient.dump"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
