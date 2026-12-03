//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
)

func main() {
	// Head issues a HEAD request and decodes its response using the established response contract.

	// Example: client HEAD request
	c := httpclient.New()
	_, err := c.Head[[]byte](context.Background(), "https://httpbin.org/get")
	fmt.Println(err == nil)
	// true
}
