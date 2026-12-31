package httpclient

import (
	"context"
	"errors"
	"io"
	"iter"
	"net/url"
	"strings"
)

// ErrRepeatedCursor reports a pagination cycle without exposing the cursor value.
var ErrRepeatedCursor = errors.New("httpclient: repeated pagination cursor")

// CursorParam selects the query parameter used by Paginate. An empty name restores "cursor".
// @group Request data
func (c Client) CursorParam(name string) *Client {
	c.cursorParam = name
	return &c
}

// Paginate lazily fetches GET pages and yields each item in response order.
// The first request omits the cursor. Reserve that query parameter for Paginate.
// A body must be reusable across pages. Use a string or byte slice instead of an io.Reader.
// An empty next cursor ends iteration, even if the last page contains items.
// Breaking the loop prevents the next request. Each iteration starts at page one.
// @group Requests
//
// Example: read users across pages
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/users", httpclienttest.Response{Body: []byte(`{"names":["Alice"],"next":"b"}`)})
//	transport.Respond("GET", "/users?cursor=b", httpclienttest.Response{Body: []byte(`{"names":["Bob"]}`)})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	type Page struct {
//		Names []string
//		Next string
//	}
//	names := client.Paginate(context.Background(), "/users", func(p Page) ([]string, string) {
//		return p.Names, p.Next
//	})
//	for name, err := range names {
//		if err != nil { return err }
//		fmt.Println(name)
//		// Alice
//		// Bob
//	}
func (c *Client) Paginate[P, T any](ctx context.Context, target string, split func(P) ([]T, string)) iter.Seq2[T, error] {
	if c == nil {
		c = Default()
	}
	if ctx == nil {
		ctx = context.Background()
	}
	param := c.cursorParam
	if param == "" {
		param = "cursor"
	}
	return func(yield func(T, error) bool) {
		var zero T
		if split == nil {
			yield(zero, errors.New("httpclient: missing page extractor"))
			return
		}
		if _, singleUse := c.body.(io.Reader); singleUse {
			yield(zero, errors.New("httpclient: pagination requires a reusable body, use a string or []byte"))
			return
		}
		path, _, _ := strings.Cut(target, "#")
		_, raw, _ := strings.Cut(path, "?")
		query, err := url.ParseQuery(raw + "&" + c.query)
		if err != nil {
			yield(zero, err)
			return
		}
		if query.Has(param) {
			yield(zero, errors.New("httpclient: pagination cursor already set"))
			return
		}
		seen := make(map[string]bool)
		pageClient := c
		for {
			page, err := pageClient.Get[P](ctx, target)
			if err != nil {
				yield(zero, err)
				return
			}
			items, next := split(page)
			for _, item := range items {
				if err := ctx.Err(); err != nil {
					yield(zero, err)
					return
				}
				if !yield(item, nil) {
					return
				}
			}
			if next == "" {
				return
			}
			if seen[next] {
				yield(zero, ErrRepeatedCursor)
				return
			}
			seen[next] = true
			pageClient = c.Query(param, next)
		}
	}
}
