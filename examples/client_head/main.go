//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"log"
)

func main() {
	// Head issues a HEAD request. A successful HEAD response has an empty body.

	// Example: HEAD request
	c := httpclient.New()
	body, err := c.Head[string](context.Background(), "https://httpbin.org/get")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(body))
	// 0
}
