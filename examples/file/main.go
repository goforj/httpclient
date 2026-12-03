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
	// File attaches a file from disk as multipart form data.

	// Example: upload a file
	dir, err := os.MkdirTemp("", "httpclient-upload-")
	if err != nil {
		log.Print(err)
		return
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		log.Print(err)
		return
	}

	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.File("file", path),
	)
	if err != nil {
		log.Print(err)
		return
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
