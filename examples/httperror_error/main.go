//go:build ignore
// +build ignore

package main

import (
	"context"
	"errors"
	"github.com/goforj/httpclient"
)

func main() {
	// Error returns a short, human-friendly summary of the HTTP error.

	// Example: check for HTTP errors
	type User struct {
		Name string `json:"name"`
	}

	c := httpclient.New()
	res, err := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/status/404")
	httpclient.Dump(res) // dumps map[string]any
	// map[string]interface {}(nil)
	var httpErr *httpclient.HTTPError
	if errors.As(err, &httpErr) {
		_ = httpErr.StatusCode
	}
}
