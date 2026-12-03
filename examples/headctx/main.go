//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// HeadCtx issues a HEAD request using the provided client and context.
	// It remains available for compatibility; new code can use Client.HeadCtx.

	// Example: context-aware HEAD
	ctx := context.Background()
	c := httpclient.New()
	_, err := httpclient.HeadCtx[string](c, ctx, "https://httpbin.org/get")
	if err != nil {
		return
	}
}
