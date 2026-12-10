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
	// Options issues an OPTIONS request and decodes its response.

	// Example: OPTIONS request
	c := httpclient.New()
	body, err := c.Options[string](context.Background(), "https://httpbin.org/get")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(body))
	// 0
}
