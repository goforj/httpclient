//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"os"
)

// run demonstrates Query.
func run() error {
	// Query appends a query parameter. Repeated keys retain all their values.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders?state=paid&page=2", httpclienttest.Response{})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Query("state", "paid").Query("page", "2").Get[string](context.Background(), "/orders")
	if err != nil {
		return err
	}
	fmt.Println(transport.Requests()[0].URL)
	// https://api.example.test/orders?state=paid&page=2
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
