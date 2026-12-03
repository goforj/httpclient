//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// File attaches a file from disk as multipart form data.

	// Example: upload a file
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](c, "https://httpbin.org/post", nil, httpclient.File("file", "/tmp/report.txt"))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   files => #map[string]interface {} {
	//     file => "hello" #string
	//   }
	// }
}
