//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"strings"
)

func main() {
	// FileReader attaches a file from a reader as multipart form data.

	// Example: upload from reader
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.FileReader("file", "report.txt", strings.NewReader("hello")))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   files => #map[string]interface {} {
	//     file => "hello" #string
	//   }
	// }
}
