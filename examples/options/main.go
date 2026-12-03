//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
)

func main() {
	// Options issues an OPTIONS request using the provided client.
	// Client.Options offers the same operation as a method.

	// Example: OPTIONS request
	c := httpclient.New()
	body, err := httpclient.Options[string](context.Background(), c, "https://httpbin.org/get")
	if err != nil {
		panic(err)
	}
	fmt.Println(len(body))
	// 0
}
