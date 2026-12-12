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
	// Send returns every HTTP status without buffering. The caller closes the response body.

	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotModified})
	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
	resp, err := client.Header("If-None-Match", `"v1"`).Send(context.Background(), http.MethodGet, "/orders/42")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	fmt.Println(resp.StatusCode)
	// 304
}
