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

// run demonstrates Post.
func run() error {
	// Post issues a POST request and returns the decoded response.

	var transport httpclienttest.Transport
	transport.Respond("POST", "/orders", httpclienttest.Response{StatusCode: 201, Body: []byte(`{"id":42}`)})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	order, err := client.Post[map[string]int](context.Background(), "/orders", map[string]int{"quantity": 2})
	if err != nil {
		return err
	}
	fmt.Println(order["id"])
	// 42
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
