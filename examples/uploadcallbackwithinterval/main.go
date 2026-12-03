//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
	"log"
	"time"
)

func main() {
	// UploadCallbackWithInterval registers a callback for upload progress with a minimum interval.

	// Example: throttle upload progress updates
	client := httpclient.New()
	res, err := client.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil,
		httpclient.FileBytes("file", "report.txt", []byte("hello")),
		httpclient.UploadCallbackWithInterval(func(info req.UploadInfo) {
			percent := float64(info.UploadedSize) / float64(info.FileSize) * 100
			fmt.Printf("\rprogress: %.1f%% (%.0f bytes)", percent, float64(info.UploadedSize))
			if info.FileSize > 0 && info.UploadedSize >= info.FileSize {
				fmt.Print("\n")
			}
		}, 200*time.Millisecond),
	)
	if err != nil {
		log.Fatal(err)
	}
	httpclient.Dump(res["files"])
	// #map[string]interface {} {
	//    file => "hello" #string
	// }
}
