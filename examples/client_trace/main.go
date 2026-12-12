//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"net/http"
	"net/http/httptest"
	"os"
)

// run demonstrates Trace.
func run() error {
	// Trace saves a snapshot when the request returns. Each concurrent call needs its own destination.

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ready")
	}))
	defer server.Close()
	var trace httpclient.Trace
	body, err := httpclient.New().Trace(&trace).Get[string](context.Background(), server.URL)
	if err != nil {
		return err
	}
	fmt.Println(body, trace.Total >= trace.FirstByte)
	// ready true
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
