package httpclient

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"strings"
	"testing"

	"goforj.dev/httpclient/httpclienttest"
)

// itemPage models an endpoint whose continuation may outlive an empty page.
type itemPage struct {
	Items []int
	Next  string
}

// unpackPage exercises inference from a named callback.
func unpackPage(p itemPage) ([]int, string) { return p.Items, p.Next }

// TestPaginate checks lazy starts, independent runs, escaping and early stops.
func TestPaginate(t *testing.T) {
	var transport httpclienttest.Transport
	client := New().BaseURL("https://example.test").Transport(&transport).Header("X-Test", "ok").Query("n", "2")
	pages := client.CursorParam("after").Paginate(nil, "/items", unpackPage)
	if len(transport.Requests()) != 0 {
		t.Fatal("eager request")
	}
	for range 2 {
		transport.Respond("GET", "/items?n=2", httpclienttest.Response{Body: []byte(`{"next":"a&+"}`)})
		transport.Respond("GET", "/items?n=2&after=a%26%2B", httpclienttest.Response{Body: []byte(`{"items":[7,8],"next":"more"}`)})
		for item, err := range pages {
			if item != 7 || err != nil {
				t.Fatal(item, err)
			}
			break
		}
	}
	if len(transport.Requests()) != 4 || client.cursorParam != "" {
		t.Fatal(transport.Requests())
	}
	for _, r := range transport.Requests() {
		if r.Header.Get("X-Test") != "ok" {
			t.Fatal(r)
		}
	}
}

// TestPaginationErrors checks terminal failures and guards against cursor cycles.
func TestPaginationErrors(t *testing.T) {
	var transport httpclienttest.Transport
	client := New().BaseURL("https://example.test").Transport(&transport)
	transport.Respond("GET", "/items", httpclienttest.Response{Body: []byte(`{"items":[1],"next":"x"}`)})
	transport.Respond("GET", "/items?cursor=x", httpclienttest.Response{Body: []byte(`{"next":"y"}`)})
	transport.Respond("GET", "/items?cursor=y", httpclienttest.Response{Body: []byte(`{"next":"x"}`)})
	count := 0
	for item, err := range client.Paginate(nil, "/items", unpackPage) {
		count++
		if count == 1 && (item != 1 || err != nil) || count == 2 && !errors.Is(err, ErrRepeatedCursor) {
			t.Fatal(count, item, err)
		}
	}
	if count != 2 {
		t.Fatal(count)
	}
	transport.Respond("GET", "/bad", httpclienttest.Response{StatusCode: http.StatusBadGateway})
	for _, seq := range []iter.Seq2[int, error]{
		client.Paginate(nil, "/bad", unpackPage),
		client.Paginate(nil, "/items?cursor=a", unpackPage),
		client.Paginate(nil, "/items?x=%", unpackPage),
		client.Paginate[itemPage, int](nil, "/items", nil),
		(*Client)(nil).Paginate(nil, "/items?cursor=b", unpackPage),
	} {
		n := 0
		for _, err := range seq {
			if err == nil {
				t.Fatal("expected error")
			}
			n++
		}
		if n != 1 {
			t.Fatal(n)
		}
	}
	if len(transport.Requests()) != 4 {
		t.Fatal(transport.Requests())
	}
}

// TestPaginationCompletion checks cancellation between items and a normal final page.
func TestPaginationCompletion(t *testing.T) {
	for _, stop := range []bool{true, false} {
		var transport httpclienttest.Transport
		client := New().BaseURL("https://example.test").Transport(&transport)
		transport.Respond("GET", "/items", httpclienttest.Response{Body: []byte(`{"items":[1,2]}`)})
		ctx, cancel := context.WithCancel(context.Background())
		n := 0
		for item, err := range client.Paginate(ctx, "/items", unpackPage) {
			n++
			if n == 2 && stop {
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			} else if err != nil || item != n {
				t.Fatal(item, err)
			}
			if stop {
				cancel()
			}
		}
		cancel()
		if n != 2 {
			t.Fatal(n)
		}
	}
}

// TestPaginateReader rejects a one-shot body before it can disappear from a later page.
func TestPaginateReader(t *testing.T) {
	var transport httpclienttest.Transport
	transport.Respond("GET", "/items", httpclienttest.Response{Body: []byte(`{"next":"b"}`)})
	transport.Respond("GET", "/items?cursor=b", httpclienttest.Response{Body: []byte(`{"items":[2]}`)})
	client := New().BaseURL("https://example.test").Transport(&transport).Body(strings.NewReader("filter"))
	var failure error
	for _, err := range client.Paginate(t.Context(), "/items", unpackPage) {
		failure = err
	}
	if failure == nil || len(transport.Requests()) != 0 {
		t.Fatal(failure, transport.Requests())
	}

	var values []int
	for item, err := range client.Body("filter").Paginate(t.Context(), "/items", unpackPage) {
		if err != nil {
			t.Fatal(err)
		}
		values = append(values, item)
	}
	if len(values) != 1 || values[0] != 2 {
		t.Fatal(values)
	}
	for _, request := range transport.Requests() {
		if string(request.Body) != "filter" {
			t.Fatal(request)
		}
	}
}
