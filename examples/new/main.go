//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"goforj.dev/httpclient"
	"goforj.dev/httpclient/httpclienttest"
	"log"
	"time"
)

func main() {
	// New sets a ten-second timeout per attempt and follows only same-origin redirects.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders", httpclienttest.Response{Body: []byte("[]")})
	client := httpclient.New().
		BaseURL("https://api.example.test").
		Timeout(5 * time.Second).
		Transport(&transport)
	orders, err := client.Get[[]int](context.Background(), "/orders")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(orders))
	// 0
}
