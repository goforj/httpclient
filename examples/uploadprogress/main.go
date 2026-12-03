//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// UploadProgress enables a default progress spinner and bar for uploads.

	// Example: upload with automatic progress
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil,
		httpclient.File("file", "/tmp/report.bin"),
		httpclient.UploadProgress(),
	)
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   files => #map[string]interface {} {
	//     file => "<file>" #string
	//   }
	// }
}
