package httpclient

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// benchmarkRoundTripper adapts a function into an in-process HTTP transport.
type benchmarkRoundTripper func(*http.Request) (*http.Response, error)

// benchmarkHTTPResponse is the decoded payload used by the hot-path measurement.
type benchmarkHTTPResponse struct {
	Name string `json:"name"`
}

// RoundTrip executes the benchmark transport callback.
func (roundTrip benchmarkRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

// BenchmarkGenericGet measures the client method without network noise.
func BenchmarkGenericGet(b *testing.B) {
	transport := benchmarkRoundTripper(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"name":"Ada"}`)),
			Request:    request,
		}, nil
	})
	c := New().Transport(transport)

	b.Run("Method", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := c.Get[benchmarkHTTPResponse](b.Context(), "https://example.test"); err != nil {
				b.Fatalf("Get: %v", err)
			}
		}
	})
	b.Run("Derived", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := c.Query("page", "2").Header("X-Trace", "abc").Get[benchmarkHTTPResponse](b.Context(), "https://example.test"); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("OneOff", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, err := New().Transport(transport).Query("page", "2").Header("X-Trace", "abc").Get[benchmarkHTTPResponse](b.Context(), "https://example.test"); err != nil {
				b.Fatal(err)
			}
		}
	})
}
