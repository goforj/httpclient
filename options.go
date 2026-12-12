package httpclient

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"
)

// BaseURL prefixes relative request paths with a server URL.
// @group Client
func (c Client) BaseURL(base string) *Client {
	c.base = base
	return &c
}

// Transport supplies a shared RoundTripper for custom protocols, instrumentation or tests.
// @group Client
func (c Client) Transport(rt http.RoundTripper) *Client {
	c.client.Transport = rt
	return &c
}

// Timeout limits each attempt through the last body read. Use the context for a total deadline.
// @group Client
func (c Client) Timeout(d time.Duration) *Client {
	c.client.Timeout = d
	return &c
}

// CookieJar shares cookie state across requests.
// @group Client
func (c Client) CookieJar(jar http.CookieJar) *Client {
	c.client.Jar = jar
	return &c
}

// Redirect replaces the same-origin policy and redirect limit. Pass nil to restore both.
// @group Client
func (c Client) Redirect(check func(*http.Request, []*http.Request) error) *Client {
	if check == nil {
		check = sameOriginRedirect
	}
	c.client.CheckRedirect = check
	return &c
}

// Before appends a hook to run before the first attempt. The hook receives a
// cleared GetBody. Replacing Body disables replay unless the hook supplies GetBody.
// A hook that replaces a stream owns the previous stream and must close it.
// @group Diagnostics
func (c Client) Before(fn func(*http.Request)) *Client {
	if fn != nil {
		c.before = append(slices.Clip(c.before), fn)
	}
	return &c
}

// CaptureResponse records the final status and headers, even on decoding or HTTP errors.
// Each in-flight request needs its own destination.
// @group Responses
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders", httpclienttest.Response{Header: http.Header{"X-Total": {"24"}}, Body: []byte("[]")})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	var meta httpclient.ResponseMetadata
//	_, err := client.CaptureResponse(&meta).Get[[]int](context.Background(), "/orders")
//	if err != nil { log.Fatal(err) }
//	fmt.Println(meta.StatusCode, meta.Header.Get("X-Total"))
//	// 200 24
func (c Client) CaptureResponse(dst *ResponseMetadata) *Client {
	c.capture = dst
	return &c
}

// Header sets a header, replacing any earlier value.
// @group Request data
func (c Client) Header(k, v string) *Client {
	c.headers = append(slices.Clip(c.headers), pair{k, v})
	return &c
}

// Headers snapshots a set of headers.
// @group Request data
func (c Client) Headers(values map[string]string) *Client {
	c.headers = slices.Grow(slices.Clip(c.headers), len(values))
	for k, v := range values {
		c.headers = append(c.headers, pair{k, v})
	}
	return &c
}

// UserAgent identifies the calling application.
// @group Client
func (c Client) UserAgent(value string) *Client { return c.Header("User-Agent", value) }

// Auth sets the authorization scheme and credentials.
// @group Authentication
func (c Client) Auth(scheme, token string) *Client {
	return c.Header("Authorization", scheme+" "+token)
}

// Bearer sets bearer credentials.
// @group Authentication
func (c Client) Bearer(token string) *Client { return c.Auth("Bearer", token) }

// Basic sets HTTP basic credentials.
// @group Authentication
func (c Client) Basic(user, password string) *Client {
	return c.Auth("Basic", base64.StdEncoding.EncodeToString([]byte(user+":"+password)))
}

// Query appends a query parameter. Repeated keys retain all their values.
// @group Request data
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders?state=paid&page=2", httpclienttest.Response{})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	_, err := client.Query("state", "paid").Query("page", "2").Get[string](context.Background(), "/orders")
//	if err != nil { log.Fatal(err) }
//	fmt.Println(transport.Requests()[0].URL)
//	// https://api.example.test/orders?state=paid&page=2
func (c Client) Query(key, value string) *Client {
	if c.query != "" {
		c.query += "&"
	}
	c.query += url.QueryEscape(key) + "=" + url.QueryEscape(value)
	return &c
}

// Path substitutes an escaped value for a {name} path segment.
// Substitutions producing a . or .. segment fail before dispatch.
// @group Request data
func (c Client) Path(name string, value any) *Client {
	c.paths = append(slices.Clip(c.paths), pair{"{" + name + "}", url.PathEscape(fmt.Sprint(value))})
	return &c
}

// Body sets a payload for Send or a typed call without an explicit payload.
// Pass one-shot readers to a single request only. For blocking streams, use an
// io.ReadCloser whose Close interrupts a concurrent Read so cancellation can finish.
// @group Request data
func (c Client) Body(value any) *Client {
	c.body = value
	return &c
}

// Form encodes fields as application/x-www-form-urlencoded.
// @group Request data
func (c Client) Form(values map[string]string) *Client {
	data := make(url.Values, len(values))
	for k, v := range values {
		data.Set(k, v)
	}
	return c.Body(data)
}

type jsonBody struct{ value any }

// JSON explicitly encodes a string, byte slice or nil as JSON.
// @group Request data
func (c Client) JSON(value any) *Client { return c.Body(jsonBody{value}) }
