//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"log"
	"net/http"
)

func main() {
	// CaptureResponse records the final status and headers, even on decoding or HTTP errors.
	// Each in-flight request needs its own destination.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders", httpclienttest.Response{Header: http.Header{"X-Total": {"24"}}, Body: []byte("[]")})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	var meta httpclient.ResponseMetadata
	_, err := client.CaptureResponse(&meta).Get[[]int](context.Background(), "/orders")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(meta.StatusCode, meta.Header.Get("X-Total"))
	// 200 24
}
