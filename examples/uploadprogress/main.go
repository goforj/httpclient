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
	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.FileBytes("file", "report.txt", []byte("hello")),
		httpclient.UploadProgress(),
	)
	if err != nil {
		panic(err)
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
