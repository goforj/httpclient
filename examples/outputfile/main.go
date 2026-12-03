//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// OutputFile streams the response body to a file path.

	// Example: download to file
	c := httpclient.New()
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/bytes/1024", httpclient.OutputFile("/tmp/file.bin"))
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
}
