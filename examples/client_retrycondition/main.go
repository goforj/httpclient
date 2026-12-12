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

// run demonstrates RetryCondition.
func run() error {
	// RetryCondition replaces the transport-error policy, including for non-idempotent methods.
	// A response can be nil on transport failures. One-shot bodies are never replayed.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42",
		httpclienttest.Response{StatusCode: http.StatusServiceUnavailable},
		httpclienttest.Response{Body: []byte("shipped")},
	)
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	order, err := client.RetryCount(1).RetryCondition(func(resp *http.Response, err error) bool {
		return err == nil && resp.StatusCode == http.StatusServiceUnavailable
	}).Get[string](context.Background(), "/orders/42")
	if err != nil {
		return err
	}
	fmt.Printf("%s after %d attempts\n", order, len(transport.Requests()))
	// shipped after 2 attempts
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
