//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
	"log"
)

func main() {
	// EnableDump buffers a single request and response in memory.
	// Read the buffered output with the underlying req response's Dump method.

	// Example: print a buffered dump
	client := httpclient.New()
	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=",
		httpclient.EnableDump(),
		httpclient.Before(func(r *req.Request) {
			r.OnAfterResponse(func(_ *req.Client, resp *req.Response) error {
				fmt.Print(resp.Dump())
				return nil
			})
		}),
	)
	if err != nil {
		log.Fatal(err)
	}
}
