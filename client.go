package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"
)

// Client reuses its transport across requests. Each configuration method returns
// a derived client, so independent callers can safely extend a shared base.
// Readers, hooks and response destinations supplied by callers retain their own lifetimes.
type Client struct {
	client                   http.Client
	base, query, cursorParam string
	headers, paths           []pair
	body                     any
	capture                  *ResponseMetadata
	before                   []func(*http.Request)
	files                    []pair
	gzip                     bool
	trace                    *Trace
	dump                     io.Writer
	retries                  int
	delay                    func(int) (time.Duration, time.Duration)
	retryIf                  func(*http.Response, error) bool
}

type pair struct{ key, value string }

// New sets a ten-second timeout per attempt and follows only same-origin redirects.
// @group Client
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders", httpclienttest.Response{Body: []byte("[]")})
//	client := httpclient.New().
//		BaseURL("https://api.example.test").
//		Timeout(5 * time.Second).
//		Transport(&transport)
//	orders, err := client.Get[[]int](context.Background(), "/orders")
//	if err != nil {
//		return err
//	}
//	fmt.Println(len(orders))
//	// 0
func New() *Client {
	return &Client{client: http.Client{Timeout: 10 * time.Second, CheckRedirect: sameOriginRedirect}}
}

// sameOriginRedirect prevents credentials and request bodies from crossing origins.
func sameOriginRedirect(req *http.Request, via []*http.Request) error {
	origin := via[0].URL
	if req.URL.Scheme != origin.Scheme || !strings.EqualFold(req.URL.Host, origin.Host) {
		return http.ErrUseLastResponse
	}
	if len(via) >= 10 {
		return fmt.Errorf("httpclient: stopped after 10 redirects")
	}
	return nil
}

var shared = New()

// Default returns the shared client.
// @group Client
func Default() *Client { return shared }

// HTTPError preserves response details for non-2xx results.
type HTTPError struct {
	StatusCode int
	Status     string
	Header     http.Header
	Body       []byte
	Truncated  bool
}

// Error identifies the failed request without disclosing its body.
// @group Responses
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotFound})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	_, err := client.Get[string](context.Background(), "/orders/42")
//	var status *httpclient.HTTPError
//	if !errors.As(err, &status) { return fmt.Errorf("expected HTTP error, got %v", err) }
//	fmt.Println(status.StatusCode)
//	// 404
func (e *HTTPError) Error() string {
	return fmt.Sprintf("httpclient: HTTP %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

// ResponseMetadata holds a snapshot of the final response headers and status.
type ResponseMetadata struct {
	StatusCode int
	Header     http.Header
}

// Send returns every HTTP status without buffering. The caller closes the response body.
// @group Requests
//
// Example:
//
//	var transport httpclienttest.Transport
//	transport.Respond("GET", "/orders/42", httpclienttest.Response{StatusCode: http.StatusNotModified})
//	client := httpclient.New().BaseURL("https://api.example.test").Transport(&transport)
//	resp, err := client.Header("If-None-Match", `"v1"`).Send(context.Background(), http.MethodGet, "/orders/42")
//	if err != nil { return err }
//	defer resp.Body.Close()
//	fmt.Println(resp.StatusCode)
//	// 304
func (c *Client) Send(ctx context.Context, method, target string) (*http.Response, error) {
	return c.send(ctx, method, target, nil)
}

// send prepares headers and a fresh request without mutating shared configuration.
func (c *Client) send(ctx context.Context, method, target string, body any) (*http.Response, error) {
	if c == nil {
		c = Default()
	}
	// A zero-value Client needs the same origin boundary as New.
	if c.client.CheckRedirect == nil {
		c = c.Redirect(nil)
	}
	if c.capture != nil {
		*c.capture = ResponseMetadata{}
	}
	if c.trace != nil {
		*c.trace = Trace{}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if body == nil {
		body = c.body
	}
	endpoint, err := c.endpoint(target)
	if err != nil {
		return nil, err
	}
	reader, media, err := c.payload(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		if closer, ok := reader.(io.Closer); ok {
			closer.Close()
		}
		return nil, err
	}
	if c.query != "" {
		if req.URL.RawQuery != "" {
			req.URL.RawQuery += "&"
		}
		req.URL.RawQuery += c.query
	}
	req.Header.Set("User-Agent", "httpclient (https://github.com/goforj/httpclient)")
	if c.gzip && reader != nil {
		req.Header.Set("Content-Encoding", "gzip")
	}
	if media != "" {
		req.Header.Set("Content-Type", media)
	}
	for _, h := range c.headers {
		req.Header.Set(h.key, h.value)
	}
	for _, hook := range c.before {
		applyHook(req, hook)
	}
	resp, err := c.execute(req)
	if resp != nil && c.capture != nil {
		*c.capture = ResponseMetadata{StatusCode: resp.StatusCode, Header: resp.Header.Clone()}
	}
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// applyHook associates a replay function only with the body it was created for.
func applyHook(req *http.Request, hook func(*http.Request)) {
	previous, replay, length := req.Body, req.GetBody, req.ContentLength
	req.GetBody = nil
	hook(req)
	if previous == nil || reflect.ValueOf(previous).Comparable() && previous == req.Body {
		if req.GetBody == nil && previous != nil {
			req.GetBody = replay
		}
		return
	}
	if req.ContentLength == length {
		req.ContentLength = 0
	}
}

// endpoint keeps credentials scoped to the configured base and preserves a base path prefix.
func (c *Client) endpoint(target string) (string, error) {
	if len(c.paths) > 0 {
		var err error
		target, err = c.substitutePath(target)
		if err != nil {
			return "", err
		}
	}
	if c.base != "" {
		ref, err := url.Parse(target)
		if err != nil {
			return "", err
		}
		if ref.IsAbs() || ref.Host != "" || strings.HasPrefix(target, "//") {
			return "", fmt.Errorf("httpclient: expected a relative URL with BaseURL")
		}
		base, err := url.Parse(c.base)
		if err != nil {
			return "", err
		}
		if base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") || base.RawQuery != "" || base.Fragment != "" || base.ForceQuery {
			return "", fmt.Errorf("httpclient: expected an HTTP base URL without query or fragment")
		}
		target = strings.TrimRight(c.base, "/") + "/" + strings.TrimLeft(target, "/")
	}
	return target, nil
}

// substitutePath preserves the original escaping outside literal path placeholders.
func (c *Client) substitutePath(target string) (string, error) {
	end := strings.IndexAny(target, "?#")
	if end < 0 {
		end = len(target)
	}
	start := 0
	if scheme, rest, found := strings.Cut(target[:end], "://"); found && !strings.Contains(scheme, "/") {
		slash := strings.IndexByte(rest, '/')
		if slash < 0 {
			return target, nil
		}
		start = len(scheme) + 3 + slash
	}
	path := target[start:end]
	// Later substitutions override the same placeholder on the base client.
	for i := len(c.paths) - 1; i >= 0; i-- {
		p := c.paths[i]
		path = strings.ReplaceAll(path, p.key, p.value)
	}
	if path != target[start:end] {
		for segment := range strings.SplitSeq(path, "/") {
			if segment == "." || segment == ".." {
				return "", fmt.Errorf("httpclient: path parameter produced a dot segment")
			}
		}
	}
	return target[:start] + path + target[end:], nil
}

// encodeBody lets net/http infer replay support for byte and string readers.
func encodeBody(value any) (io.Reader, string, error) {
	switch body := value.(type) {
	case nil:
		return nil, "", nil
	case string:
		return strings.NewReader(body), "", nil
	case []byte:
		return bytes.NewReader(body), "", nil
	case io.Reader:
		return body, "", nil
	case url.Values:
		return strings.NewReader(body.Encode()), "application/x-www-form-urlencoded", nil
	case jsonBody:
		value = body.value
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, "", err
	}
	return bytes.NewReader(data), "application/json", nil
}

// request owns typed response bodies. Only Send transfers ownership to the caller.
func (c *Client) request[T any](ctx context.Context, method, target string, body any) (T, error) {
	var out T
	resp, err := c.send(ctx, method, target, body)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		const limit = 64 << 10
		data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if err != nil {
			return out, err
		}
		return out, &HTTPError{StatusCode: resp.StatusCode, Status: resp.Status, Header: resp.Header.Clone(), Body: data[:min(limit, len(data))], Truncated: len(data) > limit}
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}
	v := reflect.ValueOf(&out).Elem()
	switch {
	case v.Kind() == reflect.String:
		v.SetString(string(data))
	case v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8:
		v.SetBytes(data)
	default:
		if len(bytes.TrimSpace(data)) != 0 {
			if err := json.Unmarshal(data, &out); err != nil {
				var zero T
				return zero, err
			}
		}
		if v.Kind() == reflect.Map && v.IsNil() {
			v.Set(reflect.MakeMap(v.Type()))
		}
		if v.Kind() == reflect.Slice && v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
	}
	return out, nil
}
