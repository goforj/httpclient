//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
)

func main() {
	// Delete issues a DELETE request and decodes its response.

	// Example: typed DELETE
	type DeleteResponse struct {
		URL string `json:"url"`
	}

	c := httpclient.New()
	res, err := c.Delete[DeleteResponse](context.Background(), "https://httpbin.org/delete")
	if err != nil {
		log.Fatal(err)
	}
	httpclient.Dump(res)
	// #main.DeleteResponse {
	//   +URL => "https://httpbin.org/delete" #string
	// }
}
