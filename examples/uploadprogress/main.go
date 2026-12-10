//go:build ignore
// +build ignore

package main

import (
	"context"
	"goforj.dev/httpclient"
	"log"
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
		log.Fatal(err)
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
