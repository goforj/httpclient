//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"github.com/goforj/httpclient"
	"log"
)

func main() {
	// DumpEachRequest buffers a dump for each request on the client.
	// Read each buffered dump with the underlying req response's Dump method.

	// Example: print a buffered response dump
	client := httpclient.New(httpclient.DumpEachRequest())
	resp, err := client.Req().R().Get("https://httpbin.org/base64/aGVsbG8=")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(resp.Dump())
}
