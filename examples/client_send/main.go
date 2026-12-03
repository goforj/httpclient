//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"net/http"
)

func main() {
	// Send returns the HTTP response when its headers arrive.
	// Every HTTP status is returned as a response. The caller must close its body.
	// Use Body, JSON, or Form to attach request data.

	// Example: inspect status and headers
	c := httpclient.New()
	res, err := c.Send(context.Background(), http.MethodGet, "https://httpbin.org/get")
	if err != nil {
		return
	}
	defer res.Body.Close()
	fmt.Println(res.StatusCode)
	// 200
}
