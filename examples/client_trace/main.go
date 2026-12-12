//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"log"
	"net/http"
	"net/http/httptest"
)

func main() {
	// Trace saves a snapshot when the request returns. Each concurrent call needs its own destination.

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ready")
	}))
	defer server.Close()
	var trace httpclient.Trace
	body, err := httpclient.New().Trace(&trace).Get[string](context.Background(), server.URL)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(body, trace.Total >= trace.FirstByte)
	// ready true
}
