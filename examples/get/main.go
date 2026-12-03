//go:build ignore
// +build ignore

package main

import (
	"context"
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
	res, _ := httpclient.Get[GetResponse](context.Background(), c, "https://httpbin.org/get")
	httpclient.Dump(res)
	// #GetResponse {
	//   URL => "https://httpbin.org/get" #string
	// }

	// Example: bind to a string body
	resString, _ := httpclient.Get[string](context.Background(), c, "https://httpbin.org/uuid")
	println(resString) // dumps string
	// {
	//   "uuid": "becbda6d-9950-4966-ae23-0369617ba065"
	// }
}
