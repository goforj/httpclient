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
	// Trace collects network timings for a single request.

	// Example: read the timing of one request
	client := httpclient.New()
	var request *req.Request
	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=",
		httpclient.Trace(),
		httpclient.Before(func(r *req.Request) {
			request = r
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Total:", request.TraceInfo().TotalTime.Round(time.Millisecond))
	// Total: 124ms
}
