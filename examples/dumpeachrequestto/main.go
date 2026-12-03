//go:build ignore
// +build ignore

package main

import (
	"bytes"
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// DumpEachRequestTo enables request-level dumps for each request and writes them to the provided output.

	// Example: dump each request to a buffer
	var buf bytes.Buffer
	c := httpclient.New(httpclient.DumpEachRequestTo(&buf))
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   uuid => "<uuid>" #string
	// }
	_ = buf.String()
}
