//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
)

func main() {
	// Get issues a GET request and decodes its response.

	// Example: bind to a struct
	type GetResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, err := c.Get[GetResponse](context.Background(), "https://httpbin.org/get")
	if err != nil {
		panic(err)
	}
	httpclient.Dump(res)
	// #main.GetResponse {
	//   +URL => "https://httpbin.org/get" #string
	// }

	// Example: read a string body using the same client
	resString, err := c.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=")
	if err != nil {
		panic(err)
	}
	fmt.Println(resString)
	// hello
}
