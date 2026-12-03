//go:build ignore
// +build ignore

package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/goforj/httpclient/httpclienttest"
	"net/http"
)

func main() {
	// Error returns a short, human-friendly summary of the HTTP error.

	// Example: read the status code from an HTTP error
	var transport httpclienttest.Transport
	transport.Respond(http.MethodGet, "/orders/42",
		httpclienttest.Response{StatusCode: http.StatusNotFound},
	)
	client := httpclient.New(
		httpclient.BaseURL("https://api.example.test"),
		httpclient.Transport(&transport),
	)
	_, err := client.Get[string](context.Background(), "/orders/42")
	var httpErr *httpclient.HTTPError
	if !errors.As(err, &httpErr) {
		panic(fmt.Sprintf("expected an HTTP error, got %v", err))
	}
	fmt.Println(httpErr.StatusCode)
	// 404
}
