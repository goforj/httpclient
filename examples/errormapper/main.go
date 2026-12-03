//go:build ignore
// +build ignore

package main

import (
	"context"
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/goforj/httpclient/httpclienttest"
	"github.com/imroc/req/v3"
	"net/http"
)

func main() {
	// ErrorMapper sets a custom error mapper for non-2xx responses.

	// Example: map a 500 response
	var transport httpclienttest.Transport
	transport.Respond(http.MethodGet, "/orders/42",
		httpclienttest.Response{StatusCode: http.StatusInternalServerError},
	)
	client := httpclient.New(
		httpclient.BaseURL("https://api.example.test"),
		httpclient.Transport(&transport),
		httpclient.ErrorMapper(func(resp *req.Response) error {
			return fmt.Errorf("orders API returned status %d", resp.StatusCode)
		}),
	)
	_, err := client.Get[string](context.Background(), "/orders/42")
	fmt.Println(err)
	// orders API returned status 500
}
