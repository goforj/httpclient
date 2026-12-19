package httpclienttest

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

// JSON returns a 200 OK response with a JSON body and content type.
// An encoding error fails the test at the fixture's call site.
func JSON(t testing.TB, value any) Response {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("httpclienttest: cannot encode JSON fixture of type %T", value)
	}
	return Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       body,
	}
}

// AssertSent checks that at least one recorded request matches the predicate.
func (transport *Transport) AssertSent(t testing.TB, match func(Request) bool) {
	t.Helper()
	requests := transport.Requests()
	if !slices.ContainsFunc(requests, match) {
		t.Errorf("httpclienttest: expected a matching request among %d recorded requests", len(requests))
	}
}

// AssertNotSent checks that no recorded request matches the predicate.
func (transport *Transport) AssertNotSent(t testing.TB, match func(Request) bool) {
	t.Helper()
	requests := transport.Requests()
	if index := slices.IndexFunc(requests, match); index >= 0 {
		request := requests[index]
		t.Errorf("httpclienttest: unexpected matching request %d (%s)", index+1, request.Method)
	}
}

// AssertSentCount checks the number of recorded requests, including retry attempts.
func (transport *Transport) AssertSentCount(t testing.TB, want int) {
	t.Helper()
	transport.mu.Lock()
	got := len(transport.requests)
	transport.mu.Unlock()
	if got != want {
		t.Errorf("httpclienttest: sent %d requests, want %d", got, want)
	}
}

// AssertDone checks that every configured reply was consumed and every request
// matched a reply. A configured transport error counts as a consumed reply.
func (transport *Transport) AssertDone(t testing.TB) {
	t.Helper()
	transport.mu.Lock()
	unused := 0
	var pending route
	for key, replies := range transport.routes {
		if len(replies) > 0 && (unused == 0 || key.method < pending.method || (key.method == pending.method && key.target < pending.target)) {
			pending = key
		}
		unused += len(replies)
	}
	unexpected, first := transport.unexpected, transport.firstUnexpected
	transport.mu.Unlock()

	if unused != 0 {
		path := "(invalid URL)"
		if target, err := url.Parse(pending.target); err == nil {
			path = target.EscapedPath()
		}
		t.Errorf("httpclienttest: unused replies: %d, including %s %s", unused, pending.method, path)
	}
	if unexpected != 0 {
		t.Errorf("httpclienttest: unexpected requests: %d, first was %s", unexpected, first)
	}
}
