package httpclienttest

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// TestTransportSequence verifies strict matching, reply order, transport errors, and recorded requests.
func TestTransportSequence(t *testing.T) {
	var transport Transport
	const target = "https://api.example.test/orders?page=2"
	header := http.Header{"Content-Type": {"application/json"}}
	body := []byte(`{"items":[]}`)
	temporary := errors.New("temporary connection failure")
	transport.Respond(http.MethodPost, "/orders?page=2", Response{Err: temporary})
	transport.Respond(http.MethodPost, "/orders?page=2", Response{Header: header, Body: body})
	transport.Respond(http.MethodPost, target, Response{StatusCode: http.StatusAccepted})
	header.Set("Content-Type", "text/plain")
	body[0] = 'X'

	client := &http.Client{Transport: &transport}
	send := func(method, url string) (*http.Response, error) {
		request, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader("input"))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("X-Request-ID", "123")
		return client.Do(request)
	}
	response, err := send(http.MethodPost, target)
	if err != nil || response.StatusCode != http.StatusAccepted {
		t.Fatalf("absolute match = %v, err = %v", response, err)
	}
	response.Body.Close()
	if _, err := send(http.MethodPost, target); !errors.Is(err, ErrUnexpectedRequest) {
		t.Fatalf("exhausted absolute match = %v", err)
	}

	const other = "https://other.example.test/orders?page=2"
	if _, err := send(http.MethodPost, other); !errors.Is(err, temporary) {
		t.Fatalf("first URI match = %v", err)
	}
	response, err = send(http.MethodPost, other)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/json" || string(got) != `{"items":[]}` {
		t.Fatalf("URI match = %d %q %q, err = %v", response.StatusCode, response.Header.Get("Content-Type"), got, err)
	}
	for _, test := range []struct{ method, url string }{
		{http.MethodPost, other},
		{http.MethodGet, target},
		{http.MethodPost, "https://other.example.test/orders?page=3"},
	} {
		if _, err := send(test.method, test.url); !errors.Is(err, ErrUnexpectedRequest) {
			t.Fatalf("%s %s = %v", test.method, test.url, err)
		}
	}
	requests := transport.Requests()
	if len(requests) != 7 {
		t.Fatalf("recorded requests = %d, want 7", len(requests))
	}
	first := requests[0]
	if first.Method != http.MethodPost || first.URL != target || first.Header.Get("X-Request-ID") != "123" || string(first.Body) != "input" {
		t.Fatalf("first request = %+v", first)
	}
	first.Header.Set("X-Request-ID", "changed")
	first.Body[0] = 'X'
	if got := transport.Requests()[0]; got.Header.Get("X-Request-ID") != "123" || string(got.Body) != "input" {
		t.Fatalf("mutated recorded request = %+v", got)
	}
}

// TestTransportBodyReadError ensures failed reads close the request body without consuming a response.
func TestTransportBodyReadError(t *testing.T) {
	var transport Transport
	var body failingBody
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.example.test/orders", &body)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.RoundTrip(request); !errors.Is(err, io.ErrUnexpectedEOF) || !body.closed {
		t.Fatalf("read error = %v, closed = %v", err, body.closed)
	}
	if len(transport.Requests()) != 0 {
		t.Fatal("recorded an incomplete request")
	}
}

// TestTransportCanceledRequest ensures a canceled request leaves the reply sequence intact.
func TestTransportCanceledRequest(t *testing.T) {
	var transport Transport
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.test/orders", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.RoundTrip(request); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled request error = %v", err)
	}
	if len(transport.Requests()) != 0 {
		t.Fatal("recorded a canceled request")
	}
}

// TestTransportConcurrentRequests checks that a reply is consumed by each concurrent caller.
func TestTransportConcurrentRequests(t *testing.T) {
	var transport Transport
	const callers = 20
	transport.Respond(http.MethodGet, "/orders", make([]Response, callers)...)
	client := &http.Client{Transport: &transport}
	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			response, err := client.Get("https://api.example.test/orders")
			if err != nil {
				t.Error(err)
				return
			}
			response.Body.Close()
		})
	}
	wg.Wait()
	if got := len(transport.Requests()); got != callers {
		t.Fatalf("recorded requests = %d, want %d", got, callers)
	}
}

// failingBody models an upload that breaks before the request can be recorded.
type failingBody struct {
	closed bool
}

// Read produces a failed body read.
func (*failingBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// Close records that the transport released the request body.
func (body *failingBody) Close() error {
	body.closed = true
	return nil
}
