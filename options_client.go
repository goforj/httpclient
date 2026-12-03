package httpclient

import (
	"net/http"
	"net/url"

	"github.com/imroc/req/v3"
)

// BaseURL sets a base URL on the client.
// @group Client Options
//
// Applies to client configuration only.
// Example: client base URL
//
//	c := httpclient.New(httpclient.BaseURL("https://httpbin.org"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "/uuid")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
func BaseURL(url string) OptionBuilder {
	return OptionBuilder{}.BaseURL(url)
}

func (b OptionBuilder) BaseURL(url string) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.SetBaseURL(url)
	}))
}

// Transport wraps the underlying transport with a custom RoundTripper.
// @group Client Options
//
// Applies to client configuration only.
// Example: wrap transport
//
//	c := httpclient.New(httpclient.Transport(http.RoundTripper(http.DefaultTransport)))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
func Transport(rt http.RoundTripper) OptionBuilder {
	return OptionBuilder{}.Transport(rt)
}

func (b OptionBuilder) Transport(rt http.RoundTripper) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		if rt == nil {
			return
		}
		c.req.Transport.WrapRoundTrip(func(http.RoundTripper) http.RoundTripper {
			return rt
		})
	}))
}

// Middleware adds request middleware to the client.
// @group Client Options
//
// Applies only to the client configuration.
// Example: add request middleware
//
//	c := httpclient.New(httpclient.Middleware(func(_ *req.Client, r *req.Request) error {
//		r.SetHeader("X-Trace", "1")
//		return nil
//	}))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     X-Trace => "1" #string
//	//   }
//	// }
func Middleware(mw ...req.RequestMiddleware) OptionBuilder {
	return OptionBuilder{}.Middleware(mw...)
}

func (b OptionBuilder) Middleware(mw ...req.RequestMiddleware) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		for _, m := range mw {
			c.req.OnBeforeRequest(m)
		}
	}))
}

// ErrorMapper sets a custom error mapper for non-2xx responses.
// @group Client Options
//
// Applies only to the client configuration.
// Example: map error responses
//
//	c := httpclient.New(httpclient.ErrorMapper(func(resp *req.Response) error {
//		return fmt.Errorf("status %d", resp.StatusCode)
//	}))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/status/500")
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
func ErrorMapper(fn ErrorMapperFunc) OptionBuilder {
	return OptionBuilder{}.ErrorMapper(fn)
}

func (b OptionBuilder) ErrorMapper(fn ErrorMapperFunc) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.errorMapper = fn
	}))
}

// Proxy sets a proxy URL for the client.
// @group Client Options
//
// Applies to client configuration only.
// Example: set proxy URL
//
//	c := httpclient.New(httpclient.Proxy("http://localhost:8080"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/get")
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
func Proxy(proxyURL string) OptionBuilder {
	return OptionBuilder{}.Proxy(proxyURL)
}

func (b OptionBuilder) Proxy(proxyURL string) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		if proxyURL == "" {
			return
		}
		c.req.SetProxyURL(proxyURL)
	}))
}

// ProxyFunc sets a proxy function for the client.
// @group Client Options
//
// Applies to client configuration only.
// Example: set proxy function
//
//	c := httpclient.New(httpclient.ProxyFunc(http.ProxyFromEnvironment))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/uuid")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
func ProxyFunc(fn func(*http.Request) (*url.URL, error)) OptionBuilder {
	return OptionBuilder{}.ProxyFunc(fn)
}

func (b OptionBuilder) ProxyFunc(fn func(*http.Request) (*url.URL, error)) OptionBuilder {
	if fn == nil {
		return b
	}
	return b.add(clientOnly(func(c *Client) {
		c.req.SetProxy(fn)
	}))
}

// CookieJar sets the cookie jar for the client.
// @group Client Options
//
// Applies to client configuration only.
// Example: set cookie jar and seed cookies
//
//	jar, _ := cookiejar.New(nil)
//	u, _ := url.Parse("https://httpbin.org")
//	jar.SetCookies(u, []*http.Cookie{
//		{Name: "session", Value: "abc123"},
//	})
//	c := httpclient.New(httpclient.CookieJar(jar))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/cookies")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   cookies => #map[string]interface {} {
//	//     session => "abc123" #string
//	//   }
//	// }
func CookieJar(jar http.CookieJar) OptionBuilder {
	return OptionBuilder{}.CookieJar(jar)
}

func (b OptionBuilder) CookieJar(jar http.CookieJar) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.SetCookieJar(jar)
	}))
}

// Redirect sets the redirect policy for the client.
// @group Client Options
//
// Applies to client configuration only.
// Example: disable redirects
//
//	c := httpclient.New(httpclient.Redirect(req.NoRedirectPolicy()))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/redirect/1")
//	httpclient.Dump(res) // dumps map[string]any
//	// map[string]interface {}(nil)
func Redirect(policies ...req.RedirectPolicy) OptionBuilder {
	return OptionBuilder{}.Redirect(policies...)
}

func (b OptionBuilder) Redirect(policies ...req.RedirectPolicy) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		if len(policies) == 0 {
			return
		}
		c.req.SetRedirectPolicy(policies...)
	}))
}
