//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Delete issues a DELETE request using the provided client.
	// Client.Delete offers the same operation as a method.

	// Example: typed DELETE
	type DeleteResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, err := httpclient.Delete[DeleteResponse](context.Background(), c, "https://httpbin.org/delete")
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps DeleteResponse
	// #DeleteResponse {
	//   URL => "https://httpbin.org/delete" #string
	// }
}
