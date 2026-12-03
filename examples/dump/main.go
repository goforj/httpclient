//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Dump prints values using the bundled godump formatter.

	// Example: dump a response
	res, _ := httpclient.Default().Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
