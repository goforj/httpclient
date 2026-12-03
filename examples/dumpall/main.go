//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
)

func main() {
	// DumpAll prints the request and response for every call made by a client.

	// Example: print all calls made by the client
	client := httpclient.New(httpclient.DumpAll())
	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=")
	if err != nil {
		log.Fatal(err)
	}
}
