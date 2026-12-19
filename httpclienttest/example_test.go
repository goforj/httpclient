package httpclienttest_test

import (
	"net/http"
	"testing"

	"goforj.dev/httpclient/httpclienttest"
)

// TestOrders checks the request and the full reply sequence without a server.
func TestOrders(t *testing.T) {
	var transport httpclienttest.Transport
	transport.Respond("GET", "/orders", httpclienttest.JSON(t, []int{42}))
	client := &http.Client{Transport: &transport}

	response, err := client.Get("https://api.example.test/orders")
	transport.AssertDone(t)
	if err != nil {
		t.Fatal("order request failed")
	}
	response.Body.Close()

	transport.AssertSentCount(t, 1)
	transport.AssertSent(t, func(r httpclienttest.Request) bool {
		return r.Method == "GET" && r.URL == "https://api.example.test/orders"
	})
	transport.AssertNotSent(t, func(r httpclienttest.Request) bool {
		return r.Method == "DELETE"
	})
}
