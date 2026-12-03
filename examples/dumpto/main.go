//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
	"os"
)

func main() {
	// DumpTo writes a single request and response to the given writer.

	// Example: print one request and response
	client := httpclient.New()
	_, err := client.Get[string](context.Background(),
		"https://httpbin.org/base64/aGVsbG8=",
		httpclient.DumpTo(os.Stdout),
	)
	if err != nil {
		log.Fatal(err)
	}
	// :method: GET
	// :path: /base64/aGVsbG8=
	// ...
	// :status: 200
	// ...
	// content-type: text/plain; charset=utf-8
	// ...
	// hello
}
