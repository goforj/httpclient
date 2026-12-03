//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
)

func main() {
	// FileBytes attaches a file from bytes as multipart form data.

	// Example: upload bytes as a file
	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.FileBytes("file", "report.txt", []byte("hello")),
	)
	if err != nil {
		log.Fatal(err)
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
