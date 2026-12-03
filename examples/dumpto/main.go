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
	// :authority: httpbin.org
	// :method: GET
	// :path: /base64/aGVsbG8=
	// :scheme: https
	// user-agent: httpclient (https://github.com/goforj/httpclient)
	// accept-encoding: gzip
	//
	// :status: 200
	// access-control-allow-credentials: true
	// access-control-allow-origin: *
	// access-control-expose-headers: Retry-After, RateLimit, RateLimit-Policy, WWW-Authenticate
	// content-length: 5
	// content-type: text/plain; charset=utf-8
	// x-content-type-options: nosniff
	// date: Thu, 03 Dec 2026 09:18:35 GMT
	//
	// hello
}
