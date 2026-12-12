package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
)

// main reports command failures to the shell.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run demonstrates recording and retrying a request without a running server.
func run() error {
	var transport httpclienttest.Transport
	transport.Respond(http.MethodGet, "/orders/42",
		httpclienttest.Response{Err: errors.New("temporary connection failure")},
		httpclienttest.Response{
			Header: http.Header{"Content-Type": {"application/json"}},
			Body:   []byte(`{"state":"shipped"}`),
		},
	)

	client := httpclient.New().
		BaseURL("https://api.example.test").
		Bearer("test-token").
		Transport(&transport).
		RetryCount(1).
		RetryFixedInterval(0)
	type Order struct {
		State string `json:"state"`
	}
	order, err := client.Get[Order](context.Background(), "/orders/42")
	if err != nil {
		return err
	}

	requests := transport.Requests()
	fmt.Printf("%s after %d requests (%s)\n", order.State, len(requests), requests[0].Header.Get("Authorization"))
	// shipped after 2 requests (Bearer test-token)
	return nil
}
