package httpclient

import (
	"encoding/base64"

	"github.com/imroc/req/v3"
)

// Auth sets the Authorization header using a scheme and token.
// @group Auth
// Applies to both client defaults and request-time overrides.
//
// Example: custom auth scheme
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Auth("Token", "abc123"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Token abc123" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Auth("Token", "abc123"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Token abc123" #string
//	//   }
//	// }
func Auth(scheme, token string) OptionBuilder {
	return OptionBuilder{}.Auth(scheme, token)
}

func (b OptionBuilder) Auth(scheme, token string) OptionBuilder {
	value := scheme + " " + token
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonHeader("Authorization", value)
		},
		func(r *req.Request) {
			r.SetHeader("Authorization", value)
		},
	))
}

// Bearer sets the Authorization header with a bearer token.
// @group Auth
// Applies to both client defaults and request-time overrides.
//
// Example: bearer auth
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Bearer("token"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Bearer token" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Bearer("token"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Bearer token" #string
//	//   }
//	// }
func Bearer(token string) OptionBuilder {
	return OptionBuilder{}.Bearer(token)
}

func (b OptionBuilder) Bearer(token string) OptionBuilder {
	value := "Bearer " + token
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonHeader("Authorization", value)
		},
		func(r *req.Request) {
			r.SetBearerAuthToken(token)
		},
	))
}

// Basic sets HTTP basic authentication headers.
// @group Auth
// Applies to both client defaults and request-time overrides.
//
// Example: basic auth
//
//	// Apply to all requests
//	c := httpclient.New(httpclient.Basic("user", "pass"))
//	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Basic dXNlcjpwYXNz" #string
//	//   }
//	// }
//
//	// Apply to a single request
//	res, _ = httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers", httpclient.Basic("user", "pass"))
//	httpclient.Dump(res) // dumps map[string]any
//	// #map[string]interface {} {
//	//   headers => #map[string]interface {} {
//	//     Authorization => "Basic dXNlcjpwYXNz" #string
//	//   }
//	// }
func Basic(user, pass string) OptionBuilder {
	return OptionBuilder{}.Basic(user, pass)
}

func (b OptionBuilder) Basic(user, pass string) OptionBuilder {
	value := "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
	return b.add(bothOption(
		func(c *Client) {
			c.req.SetCommonHeader("Authorization", value)
		},
		func(r *req.Request) {
			r.SetBasicAuth(user, pass)
		},
	))
}
