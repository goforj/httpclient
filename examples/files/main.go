//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
	"os"
	"path/filepath"
)

func main() {
	// Files attaches multiple files from disk as multipart form data.

	// Example: upload multiple files
	dir, err := os.MkdirTemp("", "httpclient-upload-")
	if err != nil {
		log.Print(err)
		return
	}
	defer os.RemoveAll(dir)

	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(first, []byte("hello"), 0o600); err != nil {
		log.Print(err)
		return
	}
	if err := os.WriteFile(second, []byte("world"), 0o600); err != nil {
		log.Print(err)
		return
	}

	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.Files(map[string]string{
			"fileA": first,
			"fileB": second,
		}),
	)
	if err != nil {
		log.Print(err)
		return
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    fileA => "hello" #string
	//    fileB => "world" #string
	// }
}
