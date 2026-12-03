//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Files attaches multiple files from disk as multipart form data.

	// Example: upload multiple files
	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.Files(map[string]string{
		"fileA": "/tmp/a.txt",
		"fileB": "/tmp/b.txt",
	}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   files => #map[string]interface {} {
	//     fileA => "hello" #string
	//     fileB => "world" #string
	//   }
	// }
}
