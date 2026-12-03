//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
)

func main() {
	// Head issues a HEAD request using the provided client.
	// Client.Head offers the same operation as a method.

	// Example: HEAD request
	c := httpclient.New()
	body, err := httpclient.Head[string](context.Background(), c, "https://httpbin.org/get")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(body))
	// 0
}
