package httpclient

import "context"

// Get issues a GET request and decodes its response.
// @group Requests
//
// Example: bind to a struct
//
//	type GetResponse struct {
//		URL string `json:"url"`
//	}
//
//	c := httpclient.New()
//	res, err := c.Get[GetResponse](context.Background(), "https://httpbin.org/get")
//	if err != nil {
//		log.Fatal(err)
//	}
//	httpclient.Dump(res)
//	// #main.GetResponse {
//	//   +URL => "https://httpbin.org/get" #string
//	// }
//
// Example: read a string body using the same client
//
//	resString, err := c.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(resString)
//	// hello
func (c *Client) Get[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodGet, url, nil, opts)
	return body, err
}

// Post issues a POST request and decodes its response.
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
//	res, err := c.Post[CreateUserResponse](context.Background(), "https://httpbin.org/post", CreateUser{Name: "Ana"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	httpclient.Dump(res)
//	// #main.CreateUserResponse {
//	//   +JSON   => #main.CreateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func (c *Client) Post[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPost, url, body, opts)
	return out, err
}

// Put issues a PUT request and decodes its response.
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
//	res, err := c.Put[UpdateUserResponse](context.Background(), "https://httpbin.org/put", UpdateUser{Name: "Ana"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	httpclient.Dump(res)
//	// #main.UpdateUserResponse {
//	//   +JSON   => #main.UpdateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func (c *Client) Put[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPut, url, body, opts)
	return out, err
}

// Patch issues a PATCH request and decodes its response.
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
//	res, err := c.Patch[UpdateUserResponse](context.Background(), "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	httpclient.Dump(res)
//	// #main.UpdateUserResponse {
//	//   +JSON   => #main.UpdateUser {
//	//     +Name => "Ana" #string
//	//   }
//	// }
func (c *Client) Patch[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPatch, url, body, opts)
	return out, err
}

// Delete issues a DELETE request and decodes its response.
// @group Requests
//
// Example: typed DELETE
//
//	type DeleteResponse struct {
//		URL string `json:"url"`
//	}
//
//	c := httpclient.New()
//	res, err := c.Delete[DeleteResponse](context.Background(), "https://httpbin.org/delete")
//	if err != nil {
//		log.Fatal(err)
//	}
//	httpclient.Dump(res)
//	// #main.DeleteResponse {
//	//   +URL => "https://httpbin.org/delete" #string
//	// }
func (c *Client) Delete[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodDelete, url, nil, opts)
	return body, err
}

// Head issues a HEAD request. A successful HEAD response has an empty body.
// @group Requests
//
// Example: HEAD request
//
//	c := httpclient.New()
//	body, err := c.Head[string](context.Background(), "https://httpbin.org/get")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(len(body))
//	// 0
func (c *Client) Head[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodHead, url, nil, opts)
	return body, err
}

// Options issues an OPTIONS request and decodes its response.
// @group Requests
//
// Example: OPTIONS request
//
//	c := httpclient.New()
//	body, err := c.Options[string](context.Background(), "https://httpbin.org/get")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(len(body))
//	// 0
func (c *Client) Options[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodOptions, url, nil, opts)
	return body, err
}
