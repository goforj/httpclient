package httpclient

import (
	"fmt"
	"net/http"

	"github.com/imroc/req/v3"
)

type HTTPError struct {
	StatusCode int
	Status     string
	Body       []byte
	Header     http.Header
}

// Error returns a short, human-friendly summary of the HTTP error.
// @group Errors
//
// Example: read the status code from an HTTP error
//
//	var transport httpclienttest.Transport
//	transport.Respond(http.MethodGet, "/orders/42",
//		httpclienttest.Response{StatusCode: http.StatusNotFound},
//	)
//	client := httpclient.New(
//		httpclient.BaseURL("https://api.example.test"),
//		httpclient.Transport(&transport),
//	)
//	_, err := client.Get[string](context.Background(), "/orders/42")
//	var httpErr *httpclient.HTTPError
//	if !errors.As(err, &httpErr) {
//		panic(fmt.Sprintf("expected an HTTP error, got %v", err))
//	}
//	fmt.Println(httpErr.StatusCode)
//	// 404
func (e *HTTPError) Error() string {
	return fmt.Sprintf("httpclient: http %d %s", e.StatusCode, e.Status)
}

func newHTTPError(resp *req.Response) *HTTPError {
	if resp == nil {
		return &HTTPError{StatusCode: 0, Status: "missing response"}
	}
	return &HTTPError{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       resp.Bytes(),
		Header:     resp.Header,
	}
}
