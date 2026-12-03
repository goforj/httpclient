//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// GetCtx issues a GET request using the provided client and context.
	// It remains available for compatibility; new code can use Client.GetCtx.

	// Example: context-aware GET
	type GetResponse struct {
		URL string `json:"url"`
	}

	ctx := context.Background()
	c := httpclient.New()
	res, err := httpclient.GetCtx[GetResponse](c, ctx, "https://httpbin.org/get")
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps GetResponse
	// #GetResponse {
	//   URL => "https://httpbin.org/get" #string
	// }
}
