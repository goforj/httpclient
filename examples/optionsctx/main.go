//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// OptionsCtx issues an OPTIONS request using the provided client and context.
	// It remains available for compatibility; new code can use Client.OptionsCtx.

	// Example: context-aware OPTIONS
	ctx := context.Background()
	c := httpclient.New()
	_, err := httpclient.OptionsCtx[string](c, ctx, "https://httpbin.org/get")
	if err != nil {
		return
	}
}
