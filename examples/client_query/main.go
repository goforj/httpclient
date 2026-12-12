//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"log"
)

func main() {
	// Query appends a query parameter. Repeated keys retain all their values.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders?state=paid&page=2", httpclienttest.Response{})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	_, err := client.Query("state", "paid").Query("page", "2").Get[string](context.Background(), "/orders")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(transport.Requests()[0].URL)
	// https://api.example.test/orders?state=paid&page=2
}
