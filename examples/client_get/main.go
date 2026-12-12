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

// run demonstrates Get.
func run() error {
	// Get issues a GET request and returns the decoded response.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42", httpclienttest.Response{Body: []byte(`{"state":"shipped"}`)})
	type Order struct {
		State string `json:"state"`
	}
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	order, err := client.Path("id", 42).Get[Order](context.Background(), "/orders/{id}")
	if err != nil {
		return err
	}
	fmt.Println(order.State)
	// shipped
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
