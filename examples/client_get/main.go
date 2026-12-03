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
	fmt.Println(err == nil, res.URL)
	// true https://httpbin.org/get
}
