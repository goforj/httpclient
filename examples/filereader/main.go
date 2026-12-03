//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
	"strings"
)

func main() {
	// FileReader attaches a file from a reader as multipart form data.

	// Example: upload from reader
	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.FileReader("file", "report.txt", strings.NewReader("hello")),
	)
	if err != nil {
		log.Fatal(err)
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
