//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"log"
	"net/http"
)

func main() {
	// Gzip compresses outgoing bodies. In-memory payloads remain replayable.

	var transport httpclienttest.Transport
	transport.Respond("POST", "/events", httpclienttest.Response{StatusCode: http.StatusAccepted})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Gzip().Post[string](context.Background(), "/events", map[string]string{"state": "paid"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(transport.Requests()[0].Header.Get("Content-Encoding"))
	// gzip
}
