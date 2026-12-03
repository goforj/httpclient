//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Head issues a HEAD request using the provided client.
	// It remains available for compatibility; new code can use Client.Head.

	// Example: HEAD request
	c := httpclient.New()
	_, err := httpclient.Head[string](context.Background(), c, "https://httpbin.org/get")
	if err != nil {
		return
	}
}
