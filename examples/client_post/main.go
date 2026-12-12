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
	// Post issues a POST request and returns the decoded response.

	var transport httpclienttest.Transport
	transport.Respond("POST", "/orders", httpclienttest.Response{StatusCode: 201, Body: []byte(`{"id":42}`)})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	order, err := client.Post[map[string]int](context.Background(), "/orders", map[string]int{"quantity": 2})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(order["id"])
	// 42
}
