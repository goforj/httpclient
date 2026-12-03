//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Options issues an OPTIONS request using the provided client.
	// It remains available for compatibility; new code can use Client.Options.

	// Example: OPTIONS request
	c := httpclient.New()
	_, err := httpclient.Options[string](context.Background(), c, "https://httpbin.org/get")
	if err != nil {
		return
	}
}
