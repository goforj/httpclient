//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/goforj/httpclient/httpclienttest"
	"github.com/imroc/req/v3"
	"log"
	"net/http"
)

func main() {
	// RetryCondition replaces the default retry condition for a request.
	// Set RetryCount to enable retries. A transport failure can leave the HTTP response absent.

	// Example: retry once after a 503 response
	var transport httpclienttest.Transport
	transport.Respond(http.MethodGet, "/orders/42",
		httpclienttest.Response{StatusCode: http.StatusServiceUnavailable},
		httpclienttest.Response{Body: []byte("shipped")},
	)
	client := httpclient.New(
		httpclient.BaseURL("https://api.example.test"),
		httpclient.Transport(&transport),
		httpclient.RetryCount(1),
		httpclient.RetryFixedInterval(0),
		httpclient.RetryCondition(func(resp *req.Response, _ error) bool {
			return resp != nil && resp.Response != nil && resp.StatusCode == http.StatusServiceUnavailable
		}),
	)
	body, err := client.Get[string](context.Background(), "/orders/42")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s after %d attempts\n", body, len(transport.Requests()))
	// shipped after 2 attempts
}
