//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// FileBytes attaches a file from bytes as multipart form data.

	// Example: upload bytes as a file
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](c, "https://httpbin.org/post", nil, httpclient.FileBytes("file", "report.txt", []byte("hello")))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   files => #map[string]interface {} {
	//     file => "hello" #string
	//   }
	// }
}
