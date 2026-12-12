//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"net/http"
	"os"
)

// run demonstrates Send.
func run() error {
	// Send returns every HTTP status without buffering. The caller closes the response body.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotModified})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	resp, err := client.Header("If-None-Match", `"v1"`).Send(context.Background(), http.MethodGet, "/orders/42")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	fmt.Println(resp.StatusCode)
	// 304
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
