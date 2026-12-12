//go:build ignore
// +build ignore

package main

import (
	"context"
	"errors"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"log"
	"net/http"
)

func main() {
	// Error identifies the failed request without disclosing its body.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotFound})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Get[string](context.Background(), "/orders/42")
	var status *httpclient.HTTPError
	if !errors.As(err, &status) {
		log.Fatalf("expected HTTP error, got %v", err)
	}
	fmt.Println(status.StatusCode)
	// 404
}
