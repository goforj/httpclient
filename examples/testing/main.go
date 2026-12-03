package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/goforj/httpclient"
	"github.com/goforj/httpclient/httpclienttest"
)

// main demonstrates recording and retrying a request without a running server.
func main() {
	var transport httpclienttest.Transport
	transport.Respond(http.MethodGet, "/orders/42",
		httpclienttest.Response{Err: errors.New("temporary connection failure")},
		httpclienttest.Response{
			Header: http.Header{"Content-Type": {"application/json"}},
			Body:   []byte(`{"state":"shipped"}`),
		},
	)

	client := httpclient.New(
		httpclient.BaseURL("https://api.example.test"),
		httpclient.Bearer("test-token"),
		httpclient.Transport(&transport),
		httpclient.RetryCount(1).RetryFixedInterval(0),
	)
	type Order struct {
		State string `json:"state"`
	}
	order, err := client.Get[Order](context.Background(), "/orders/42")
	if err != nil {
		log.Fatal(err)
	}

	requests := transport.Requests()
	fmt.Printf("%s after %d requests (%s)\n", order.State, len(requests), requests[0].Header.Get("Authorization"))
	// shipped after 2 requests (Bearer test-token)
}
