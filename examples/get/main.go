//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
)

func main() {
	// Get issues a GET request using the provided client.
	// Client.Get offers the same operation as a method.

	// Example: bind to a struct
	type GetResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, err := httpclient.Get[GetResponse](context.Background(), c, "https://httpbin.org/get")
	if err != nil {
		panic(err)
	}
	httpclient.Dump(res)
	// #main.GetResponse {
	//   +URL => "https://httpbin.org/get" #string
	// }

	// Example: bind to a string body
	resString, err := httpclient.Get[string](context.Background(), c, "https://httpbin.org/base64/aGVsbG8=")
	if err != nil {
		panic(err)
	}
	fmt.Println(resString)
	// hello
}
