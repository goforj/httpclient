package httpclient

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/imroc/req/v3"
)

const defaultTimeout = 10 * time.Second
const defaultUserAgent = "httpclient (https://github.com/goforj/httpclient)"

var (
	defaultClient *Client
	defaultOnce   sync.Once
)

// Client wraps a req client with typed helpers and defaults.
// @group Client
type Client struct {
	req         *req.Client
	errorMapper ErrorMapperFunc
}

// New creates a reusable client with optional defaults for each request.
// @group Client
//
// Example: configure a base URL and timeout
//
//	_ = httpclient.New(
//		httpclient.BaseURL("https://api.github.com"),
//		httpclient.Timeout(5*time.Second),
//	)
func New(opts ...Option) *Client {
	c := &Client{
		req: req.C().SetTimeout(defaultTimeout).SetUserAgent(defaultUserAgent).
			OnBeforeRequest(func(_ *req.Client, r *req.Request) error {
				return r.Context().Err()
			}),
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt.applyClient(c)
	}
	if _, ok := os.LookupEnv("HTTP_TRACE"); ok {
		c.req.EnableDumpAll()
	}
	return c
}

// Default returns the shared default client.
// @group Client
func Default() *Client {
	defaultOnce.Do(func() {
		defaultClient = New()
	})
	return defaultClient
}

// Req returns the underlying req client for advanced usage.
// @group Client
func (c *Client) Req() *req.Client {
	return c.req
}

// Raw returns the underlying req client for chaining raw requests.
// @group Client
func (c *Client) Raw() *req.Client {
	return c.req
}

func (c *Client) clone() *Client {
	if c == nil {
		return New()
	}
	return &Client{
		req:         c.req.Clone(),
		errorMapper: c.errorMapper,
	}
}

// Get issues a GET request using the provided client.
// Client.Get offers the same operation as a method.
// @group Requests
//
// Example: bind to a struct
//
//	type GetResponse struct {
//		URL string `json:"url"`
//	}
//
//	c := httpclient.New()
//	res, err := httpclient.Get[GetResponse](context.Background(), c, "https://httpbin.org/get")
//	if err != nil {
//		panic(err)
//	}
//	httpclient.Dump(res)
//	// #main.GetResponse {
//	//   +URL => "https://httpbin.org/get" #string
//	// }
//
// Example: bind to a string body
//
//	resString, err := httpclient.Get[string](context.Background(), c, "https://httpbin.org/base64/aGVsbG8=")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(resString)
//	// hello
func Get[T any](ctx context.Context, client *Client, url string, opts ...Option) (T, error) {
	body, _, err := do[T](client, ctx, methodGet, url, nil, opts)
	return body, err
}

// Post issues a POST request using the provided client.
// Client.Post offers the same operation as a method.
// @group Requests
//
// Example: typed POST
//
//	type CreateUser struct {
//		Name string `json:"name"`
//	}
//	type CreateUserResponse struct {
//		JSON CreateUser `json:"json"`
//	}
//
//	c := httpclient.New()
//	res, err := httpclient.Post[CreateUser, CreateUserResponse](context.Background(), c, "https://httpbin.org/post", CreateUser{Name: "Ana"})
//	if err != nil {
//		panic(err)
//	}
//	httpclient.Dump(res)
//	// #main.CreateUserResponse {
//	//   +JSON   => #main.CreateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func Post[In any, Out any](ctx context.Context, client *Client, url string, body In, opts ...Option) (Out, error) {
	out, _, err := do[Out](client, ctx, methodPost, url, body, opts)
	return out, err
}

// Put issues a PUT request using the provided client.
// Client.Put offers the same operation as a method.
// @group Requests
//
// Example: typed PUT
//
//	type UpdateUser struct {
//		Name string `json:"name"`
//	}
//	type UpdateUserResponse struct {
//		JSON UpdateUser `json:"json"`
//	}
//
//	c := httpclient.New()
//	res, err := httpclient.Put[UpdateUser, UpdateUserResponse](context.Background(), c, "https://httpbin.org/put", UpdateUser{Name: "Ana"})
//	if err != nil {
//		panic(err)
//	}
//	httpclient.Dump(res)
//	// #main.UpdateUserResponse {
//	//   +JSON   => #main.UpdateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func Put[In any, Out any](ctx context.Context, client *Client, url string, body In, opts ...Option) (Out, error) {
	out, _, err := do[Out](client, ctx, methodPut, url, body, opts)
	return out, err
}

// Patch issues a PATCH request using the provided client.
// Client.Patch offers the same operation as a method.
// @group Requests
//
// Example: typed PATCH
//
//	type UpdateUser struct {
//		Name string `json:"name"`
//	}
//	type UpdateUserResponse struct {
//		JSON UpdateUser `json:"json"`
//	}
//
//	c := httpclient.New()
//	res, err := httpclient.Patch[UpdateUser, UpdateUserResponse](context.Background(), c, "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
//	if err != nil {
//		panic(err)
//	}
//	httpclient.Dump(res)
//	// #main.UpdateUserResponse {
//	//   +JSON   => #main.UpdateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func Patch[In any, Out any](ctx context.Context, client *Client, url string, body In, opts ...Option) (Out, error) {
	out, _, err := do[Out](client, ctx, methodPatch, url, body, opts)
	return out, err
}

// Delete issues a DELETE request using the provided client.
// Client.Delete offers the same operation as a method.
// @group Requests
//
// Example: typed DELETE
//
//	type DeleteResponse struct {
//		URL string `json:"url"`
//	}
//
//	c := httpclient.New()
//	res, err := httpclient.Delete[DeleteResponse](context.Background(), c, "https://httpbin.org/delete")
//	if err != nil {
//		panic(err)
//	}
//	httpclient.Dump(res)
//	// #main.DeleteResponse {
//	//   +URL => "https://httpbin.org/delete" #string
//	// }
func Delete[T any](ctx context.Context, client *Client, url string, opts ...Option) (T, error) {
	body, _, err := do[T](client, ctx, methodDelete, url, nil, opts)
	return body, err
}

// Head issues a HEAD request using the provided client.
// Client.Head offers the same operation as a method.
// @group Requests
//
// Example: HEAD request
//
//	c := httpclient.New()
//	body, err := httpclient.Head[string](context.Background(), c, "https://httpbin.org/get")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(len(body))
//	// 0
func Head[T any](ctx context.Context, client *Client, url string, opts ...Option) (T, error) {
	body, _, err := do[T](client, ctx, methodHead, url, nil, opts)
	return body, err
}

// Options issues an OPTIONS request using the provided client.
// Client.Options offers the same operation as a method.
// @group Requests
//
// Example: OPTIONS request
//
//	c := httpclient.New()
//	body, err := httpclient.Options[string](context.Background(), c, "https://httpbin.org/get")
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(len(body))
//	// 0
func Options[T any](ctx context.Context, client *Client, url string, opts ...Option) (T, error) {
	body, _, err := do[T](client, ctx, methodOptions, url, nil, opts)
	return body, err
}

// Do executes a pre-configured req request and returns the decoded body and response.
// The caller context controls cancellation and deadlines. Values added to the request during setup remain available.
// @group Requests
//
// Example: advanced request with response access
//
//	r := req.C().R().SetHeader("X-Trace", "1")
//	r.SetURL("https://httpbin.org/headers")
//	r.Method = http.MethodGet
//
//	res, rawResp, err := httpclient.Do[map[string]any](context.Background(), r)
//	if err != nil {
//		return
//	}
//	httpclient.Dump(res)
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     X-Trace => "1" #string
//	//   }
//	// }
//	println(rawResp.StatusCode)
func Do[T any](ctx context.Context, r *req.Request) (T, *req.Response, error) {
	var out T

	if r == nil {
		return out, nil, fmt.Errorf("httpclient: nil request")
	}
	if ctx != nil {
		original := r.Context()
		defer r.SetContext(original)
		r.SetContext(requestContext{Context: ctx, values: original})
	}
	if err := r.Context().Err(); err != nil {
		return out, nil, err
	}
	restoreRetry := prepareRetry(r, false)
	defer restoreRetry()

	rawKind := rawKindOf[T]()
	if rawKind == rawNone {
		r.SetSuccessResult(&out)
	}

	resp := r.Do()
	if err := r.Context().Err(); err != nil {
		return out, resp, err
	}
	if resp.Err != nil {
		return out, resp, resp.Err
	}
	if resp.IsSuccessState() {
		if rawKind != rawNone {
			out = decodeRaw[T](resp)
		}
		if rawKind == rawNone && isEmptyBody(resp) {
			ensureNonNil(&out)
		}
		return out, resp, nil
	}

	return out, resp, newHTTPError(resp)
}

// requestContext preserves values installed during req setup, including its request-scoped dump config.
type requestContext struct {
	context.Context
	values context.Context
}

// Value gives the caller context priority over values installed during request setup.
func (ctx requestContext) Value(key any) any {
	if value := ctx.Context.Value(key); value != nil {
		return value
	}
	return ctx.values.Value(key)
}

// Send returns the HTTP response when its headers arrive.
// Every HTTP status is returned as a response. The caller must close its body.
// Use Body, JSON, or Form to attach request data.
// @group Requests
//
// Example: inspect status and headers
//
//	c := httpclient.New()
//	res, err := c.Send(context.Background(), http.MethodGet, "https://httpbin.org/get")
//	if err != nil {
//		return
//	}
//	defer res.Body.Close()
//	fmt.Println(res.StatusCode)
//	// 200
func (c *Client) Send(ctx context.Context, method, url string, opts ...Option) (*http.Response, error) {
	_, request, err := prepareRequest(c, ctx, nil, opts)
	if err != nil {
		return nil, err
	}
	request.DisableAutoReadResponse()
	restoreRetry := prepareRetry(request, true)
	defer restoreRetry()

	response, err := request.Send(method, url)
	if err != nil {
		closeResponseBody(response)
		return nil, err
	}
	return response.Response, nil
}

// do decodes successful responses while retaining the client's configured status policy.
func do[T any](client *Client, ctx context.Context, method, url string, body any, opts []Option) (T, *req.Response, error) {
	var out T

	client, request, err := prepareRequest(client, ctx, body, opts)
	if err != nil {
		return out, nil, err
	}
	restoreRetry := prepareRetry(request, false)
	defer restoreRetry()

	rawKind := rawKindOf[T]()
	if rawKind == rawNone {
		request.SetSuccessResult(&out)
	}

	resp, err := request.Send(method, url)
	if err != nil {
		if resp != nil && resp.IsSuccessState() && rawKind == rawNone && isEmptyBody(resp) {
			ensureNonNil(&out)
			return out, resp, nil
		}
		return out, resp, err
	}
	if resp.IsSuccessState() {
		if rawKind != rawNone {
			out = decodeRaw[T](resp)
		}
		if rawKind == rawNone {
			ensureNonNil(&out)
		}
		return out, resp, nil
	}

	return out, resp, client.mapError(resp)
}

// prepareRequest applies per-call settings without changing the reusable client's defaults.
func prepareRequest(client *Client, ctx context.Context, body any, opts []Option) (*Client, *req.Request, error) {
	if ctx != nil && ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	if client == nil {
		client = Default()
	}
	if len(opts) != 0 {
		client = client.clone()
		for _, opt := range opts {
			if opt == nil {
				continue
			}
			opt.applyClient(client)
		}
	}

	request := client.req.R()
	if ctx != nil {
		request.SetContext(ctx)
	}
	if body != nil {
		setBody(request, body)
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt.applyRequest(request)
	}
	if err, ok := request.Context().Value(dumpFileErrorKey{}).(error); ok {
		return nil, nil, err
	}
	return client, request, nil
}

func (c *Client) mapError(resp *req.Response) error {
	if c.errorMapper != nil {
		return c.errorMapper(resp)
	}
	return newHTTPError(resp)
}

const (
	methodGet     = "GET"
	methodPost    = "POST"
	methodPut     = "PUT"
	methodPatch   = "PATCH"
	methodDelete  = "DELETE"
	methodHead    = "HEAD"
	methodOptions = "OPTIONS"
)
