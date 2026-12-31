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

// run demonstrates Paginate.
func run() error {
	// Paginate lazily fetches GET pages and yields each item in response order.
	// The first request omits the cursor. Reserve that query parameter for Paginate.
	// A body must be reusable across pages. Use a string or byte slice instead of an io.Reader.
	// An empty next cursor ends iteration, even if the last page contains items.
	// Breaking the loop prevents the next request. Each iteration starts at page one.

	// Example: read users across pages
	var transport httpclienttest.Transport
	transport.Respond("GET", "/users", httpclienttest.Response{Body: []byte(`{"names":["Alice"],"next":"b"}`)})
	transport.Respond("GET", "/users?cursor=b", httpclienttest.Response{Body: []byte(`{"names":["Bob"]}`)})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	type Page struct {
		Names []string
		Next  string
	}
	names := client.Paginate(context.Background(), "/users", func(p Page) ([]string, string) {
		return p.Names, p.Next
	})
	for name, err := range names {
		if err != nil {
			return err
		}
		fmt.Println(name)
		// Alice
		// Bob
	}
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
