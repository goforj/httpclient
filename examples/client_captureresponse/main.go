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

// run demonstrates CaptureResponse.
func run() error {
	// CaptureResponse records the final status and headers, even on decoding or HTTP errors.
	// Each in-flight request needs its own destination.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders", httpclienttest.Response{Header: http.Header{"X-Total": {"24"}}, Body: []byte("[]")})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	var meta httpclient.ResponseMetadata
	_, err := client.CaptureResponse(&meta).Get[[]int](context.Background(), "/orders")
	if err != nil {
		return err
	}
	fmt.Println(meta.StatusCode, meta.Header.Get("X-Total"))
	// 200 24
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
