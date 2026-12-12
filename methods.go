package httpclient

import (
	"context"
	"net/http"
)

// Get issues a GET request and returns the decoded response.
// @group Requests
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders/42", httpclienttest.Response{Body: []byte(`{"state":"shipped"}`)})
//	type Order struct { State string `json:"state"` }
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	order, err := client.Path("id", 42).Get[Order](context.Background(), "/orders/{id}")
//	if err != nil { log.Fatal(err) }
//	fmt.Println(order.State)
//	// shipped
func (c *Client) Get[T any](ctx context.Context, target string) (T, error) {
	return c.request[T](ctx, http.MethodGet, target, nil)
}

// Post issues a POST request and returns the decoded response.
// @group Requests
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("POST", "/orders", httpclienttest.Response{StatusCode: 201, Body: []byte(`{"id":42}`)})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	order, err := client.Post[map[string]int](context.Background(), "/orders", map[string]int{"quantity": 2})
//	if err != nil { log.Fatal(err) }
//	fmt.Println(order["id"])
//	// 42
func (c *Client) Post[T any](ctx context.Context, target string, body any) (T, error) {
	return c.request[T](ctx, http.MethodPost, target, body)
}

// Put issues a PUT request and returns the decoded response.
// @group Requests
func (c *Client) Put[T any](ctx context.Context, target string, body any) (T, error) {
	return c.request[T](ctx, http.MethodPut, target, body)
}

// Patch issues a PATCH request and returns the decoded response.
// @group Requests
func (c *Client) Patch[T any](ctx context.Context, target string, body any) (T, error) {
	return c.request[T](ctx, http.MethodPatch, target, body)
}

// Delete issues a DELETE request and returns the decoded response.
// @group Requests
func (c *Client) Delete[T any](ctx context.Context, target string) (T, error) {
	return c.request[T](ctx, http.MethodDelete, target, nil)
}

// Head issues a HEAD request and returns the decoded response.
// @group Requests
func (c *Client) Head[T any](ctx context.Context, target string) (T, error) {
	return c.request[T](ctx, http.MethodHead, target, nil)
}

// Options issues an OPTIONS request and returns the decoded response.
// @group Requests
func (c *Client) Options[T any](ctx context.Context, target string) (T, error) {
	return c.request[T](ctx, http.MethodOptions, target, nil)
}
