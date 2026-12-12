//go:build ignore
// +build ignore

package main

import (
	"context"
	"errors"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"net/http"
	"os"
)

// run demonstrates Error.
func run() error {
	// Error identifies the failed request without disclosing its body.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotFound})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Get[string](context.Background(), "/orders/42")
	var status *httpclient.HTTPError
	if !errors.As(err, &status) {
		return fmt.Errorf("expected HTTP error, got %v", err)
	}
	fmt.Println(status.StatusCode)
	// 404
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
