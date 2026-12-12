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

// run demonstrates Gzip.
func run() error {
	// Gzip compresses outgoing bodies. In-memory payloads remain replayable.

	var transport httpclienttest.Transport
	transport.Respond("POST", "/events", httpclienttest.Response{StatusCode: http.StatusAccepted})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Gzip().Post[string](context.Background(), "/events", map[string]string{"state": "paid"})
	if err != nil {
		return err
	}
	fmt.Println(transport.Requests()[0].Header.Get("Content-Encoding"))
	// gzip
	return nil
}

// main reports failures after run finishes any deferred cleanup.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
