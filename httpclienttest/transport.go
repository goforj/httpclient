// Package httpclienttest provides a recording HTTP transport for tests.
package httpclienttest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
)

// ErrUnexpectedRequest identifies a request with no remaining stubbed response.
var ErrUnexpectedRequest = errors.New("httpclienttest: unexpected request")

// Request records the method, URL, headers, and body passed to the transport.
type Request struct {
	Method string
	URL    string
	Header http.Header
	Body   []byte
}

// Response describes one reply in a transport's response sequence.
// A zero StatusCode means 200 OK. Err simulates a transport failure.
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
	Err        error
}

// Transport records requests and serves configured replies in order.
// A Transport is ready to use as a zero value and is safe for concurrent use.
type Transport struct {
	mu              sync.Mutex
	routes          map[route][]Response
	requests        []Request
	unexpected      int
	firstUnexpected string
}

// route identifies an exact HTTP method and URL or request URI.
type route struct {
	method string
	target string
}

// Respond appends replies for a method and an exact absolute URL or request URI.
// A request URI includes its query string. An absolute URL match takes priority.
// Each request consumes one reply.
func (transport *Transport) Respond(method, target string, replies ...Response) {
	transport.mu.Lock()
	defer transport.mu.Unlock()

	if transport.routes == nil {
		transport.routes = make(map[route][]Response)
	}
	key := route{method, target}
	for _, reply := range replies {
		reply.Header = reply.Header.Clone()
		reply.Body = bytes.Clone(reply.Body)
		transport.routes[key] = append(transport.routes[key], reply)
	}
}

// Requests returns independent copies of recorded requests in arrival order.
func (transport *Transport) Requests() []Request {
	transport.mu.Lock()
	defer transport.mu.Unlock()

	requests := make([]Request, len(transport.requests))
	for index, request := range transport.requests {
		request.Header = request.Header.Clone()
		request.Body = bytes.Clone(request.Body)
		requests[index] = request
	}
	return requests
}

// RoundTrip implements http.RoundTripper and consumes one configured reply.
func (transport *Transport) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		defer request.Body.Close()
		var err error
		body, err = io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
	}
	if err := request.Context().Err(); err != nil {
		return nil, err
	}

	record := Request{
		Method: request.Method,
		URL:    request.URL.String(),
		Header: request.Header.Clone(),
		Body:   body,
	}
	reply, ok := transport.takeReply(record, request.URL)
	if !ok {
		return nil, fmt.Errorf("%w: %s %s", ErrUnexpectedRequest, record.Method, request.URL.EscapedPath())
	}
	if reply.Err != nil {
		return nil, reply.Err
	}
	status := reply.StatusCode
	if status == 0 {
		status = http.StatusOK
	}

	return &http.Response{
		StatusCode:    status,
		Status:        fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        reply.Header,
		Body:          io.NopCloser(bytes.NewReader(reply.Body)),
		ContentLength: int64(len(reply.Body)),
		Request:       request,
	}, nil
}

// takeReply records a request and chooses its response in a single operation.
func (transport *Transport) takeReply(request Request, target *url.URL) (Response, bool) {
	transport.mu.Lock()
	defer transport.mu.Unlock()

	transport.requests = append(transport.requests, request)
	key := route{request.Method, request.URL}
	replies, ok := transport.routes[key]
	if !ok {
		key = route{request.Method, target.RequestURI()}
		replies = transport.routes[key]
	}
	if len(replies) == 0 {
		if transport.unexpected == 0 {
			transport.firstUnexpected = request.Method + " " + target.EscapedPath()
		}
		transport.unexpected++
		return Response{}, false
	}
	reply := replies[0]
	replies[0] = Response{}
	transport.routes[key] = replies[1:]
	return reply, true
}
