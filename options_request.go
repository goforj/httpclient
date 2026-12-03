package httpclient

import (
	"fmt"
	"io"
	"time"

	"github.com/imroc/req/v3"
)

// Header sets a header on a request or client.
// @group Request Composition
//
// Applies to both client defaults and request-time headers.
// Example: apply a header
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Header("X-Trace", "1"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     X-Trace => "1" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Header("X-Trace", "1"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     X-Trace => "1" #string
//	//   }
//	// }
func Header(key, value string) OptionBuilder {
	return OptionBuilder{}.Header(key, value)
}

func (b OptionBuilder) Header(key, value string) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonHeader(key, value)
		},
		func(r *req.Request) {
			r.SetHeader(key, value)
		},
	))
}

// Headers sets multiple headers on a request or client.
// @group Request Composition
//
// Applies to both client defaults and request-time headers.
// Example: apply headers
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Headers(map[string]string{
//		"X-Trace": "1",
//		"Accept":  "application/json",
//	}))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Accept => "application/json" #string
//	//     X-Trace => "1" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Headers(map[string]string{
//		"X-Trace": "1",
//		"Accept":  "application/json",
//	}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Accept => "application/json" #string
//	//     X-Trace => "1" #string
//	//   }
//	// }
func Headers(values map[string]string) OptionBuilder {
	return OptionBuilder{}.Headers(values)
}

func (b OptionBuilder) Headers(values map[string]string) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonHeaders(values)
		},
		func(r *req.Request) {
			r.SetHeaders(values)
		},
	))
}

func headers(values map[string]string) OptionBuilder {
	return OptionBuilder{}.Headers(values)
}

// UserAgent sets the User-Agent header on a request or client.
// @group Request Composition
//
// Applies to both client defaults and request-time headers.
// Example: set a User-Agent
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.UserAgent("my-app/1.0"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     User-Agent => "my-app/1.0" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.UserAgent("my-app/1.0"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     User-Agent => "my-app/1.0" #string
//	//   }
//	// }
func UserAgent(value string) OptionBuilder {
	return OptionBuilder{}.UserAgent(value)
}

func (b OptionBuilder) UserAgent(value string) OptionBuilder {
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetUserAgent(value)
		},
		func(r *req.Request) {
			r.SetHeader("User-Agent", value)
		},
	))
}

// Query adds query parameters as key/value pairs.
// @group Request Composition
//
// Applies to individual requests only.
// Example: add query params
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Query("q", "search"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   args => #map[string]interface {} {
//	//     q => "search" #string
//	//   }
//	// }
func Query(kv ...string) OptionBuilder {
	return OptionBuilder{}.Query(kv...)
}

func (b OptionBuilder) Query(kv ...string) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		if len(kv)%2 != 0 {
			panic("httpclient: Query expects even number of key/value arguments")
		}
		for i := 0; i < len(kv); i += 2 {
			r.AddQueryParam(kv[i], kv[i+1])
		}
	}))
}

// Queries sets query parameters from a map.
// @group Request Composition
//
// Applies to individual requests only.
// Example: add query params
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Queries(map[string]string{
//		"q":  "search",
//		"ok": "1",
//	}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   args => #map[string]interface {} {
//	//     ok => "1" #string
//	//     q => "search" #string
//	//   }
//	// }
func Queries(values map[string]string) OptionBuilder {
	return OptionBuilder{}.Queries(values)
}

func (b OptionBuilder) Queries(values map[string]string) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.SetQueryParams(values)
	}))
}

// Path sets a path parameter by name.
// @group Request Composition
//
// Applies to individual requests only.
// Example: path parameter
//
//	type User struct {
//		Name string `json:"name"`
//	}
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/anything/{id}", httpclient.Path("id", 42))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   url => "https://httpbin.org/anything/42" #string
//	// }
func Path(key string, value any) OptionBuilder {
	return OptionBuilder{}.Path(key, value)
}

func (b OptionBuilder) Path(key string, value any) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.SetPathParam(key, fmt.Sprint(value))
	}))
}

// Paths sets multiple path parameters from a map.
// @group Request Composition
//
// Applies to individual requests only.
// Example: path parameters
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/anything/{org}/users/{id}", httpclient.Paths(map[string]any{
//		"org": "goforj",
//		"id":  7,
//	}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   url => "https://httpbin.org/anything/goforj/users/7" #string
//	// }
func Paths(values map[string]any) OptionBuilder {
	return OptionBuilder{}.Paths(values)
}

func (b OptionBuilder) Paths(values map[string]any) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		params := make(map[string]string, len(values))
		for key, value := range values {
			params[key] = fmt.Sprint(value)
		}
		r.SetPathParams(params)
	}))
}

// Body sets the request body and infers JSON for structs and maps.
// @group Request Composition
//
// Applies to individual requests only.
// Example: send JSON body with inference
//
//	type Payload struct {
//		Name string `json:"name"`
//	}
//
//	c := httpclient.New()
//	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.Body(Payload{Name: "Ana"}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   json => #map[string]interface {} {
//	//     name => "Ana" #string
//	//   }
//	// }
func Body(value any) OptionBuilder {
	return OptionBuilder{}.Body(value)
}

func (b OptionBuilder) Body(value any) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		setBody(r, value)
	}))
}

// JSON forces JSON encoding for the request body (even when inference might choose differently).
// @group Request Composition
//
// Applies to individual requests only.
// Example: force JSON body
//
//	type Payload struct {
//		Name string `json:"name"`
//	}
//
//	c := httpclient.New()
//	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.JSON(Payload{Name: "Ana"}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   json => #map[string]interface {} {
//	//     name => "Ana" #string
//	//   }
//	// }
func JSON(value any) OptionBuilder {
	return OptionBuilder{}.JSON(value)
}

func (b OptionBuilder) JSON(value any) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.SetBodyJsonMarshal(value)
	}))
}

// Form sets form data for the request.
// @group Request Composition
//
// Applies to individual requests only.
// Example: submit a form
//
//	c := httpclient.New()
//	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.Form(map[string]string{
//		"name": "alice",
//	}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   form => #map[string]interface {} {
//	//     name => "alice" #string
//	//   }
//	// }
func Form(values map[string]string) OptionBuilder {
	return OptionBuilder{}.Form(values)
}

func (b OptionBuilder) Form(values map[string]string) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.SetFormData(values)
	}))
}

// Timeout sets the timeout for each HTTP attempt, including reading the response body.
// @group Request Control
//
// Use a context deadline to limit the full operation across retries.
// Example: timeout
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Timeout(2 * time.Second))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/delay/2")
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/delay/2", httpclient.Timeout(2*time.Second))
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
func Timeout(d time.Duration) OptionBuilder {
	return OptionBuilder{}.Timeout(d)
}

func (b OptionBuilder) Timeout(d time.Duration) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.SetTimeout(d)
	}))
}

// Before runs a hook before the request is sent.
// @group Request Control
//
// Applies to individual requests only.
// Example: mutate req.Request
//
//	c := httpclient.New()
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get", httpclient.Before(func(r *req.Request) {
//		r.EnableDump()
//	}))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   url => "https://httpbin.org/get" #string
//	// }
func Before(fn func(*req.Request)) OptionBuilder {
	return OptionBuilder{}.Before(fn)
}

func (b OptionBuilder) Before(fn func(*req.Request)) OptionBuilder {
	if fn == nil {
		return b
	}
	return b.add(requestOnly(func(r *req.Request) {
		fn(r)
	}))
}

func setBody(r *req.Request, value any) {
	switch value.(type) {
	case nil:
		return
	case string, []byte, io.Reader:
		r.SetBody(value)
	default:
		r.SetBodyJsonMarshal(value)
	}
}
