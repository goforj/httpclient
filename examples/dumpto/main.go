//go:build ignore
// +build ignore

package main

import (
	"bytes"
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// DumpTo enables req's request-level dump output to a writer.

	// Example: dump to a buffer
	var buf bytes.Buffer
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid", httpclient.DumpTo(&buf))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
}
