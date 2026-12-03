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
//	fmt.Println(err == nil, res.URL)
//	// true https://httpbin.org/get
func (c *Client) Get[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodGet, url, nil, opts)
	return body, err
}

// Post issues a POST request and decodes its response.
// @group Requests
//
// Example: typed POST
//
//	type CreateUser struct { Name string `json:"name"` }
//	type CreateUserResponse struct { JSON CreateUser `json:"json"` }
//
//	c := httpclient.New()
//	res, err := c.Post[CreateUserResponse](context.Background(), "https://httpbin.org/post", CreateUser{Name: "Ana"})
//	if err != nil {
//		return
//	}
//	fmt.Println(res.JSON.Name)
//	// Ana
func (c *Client) Post[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPost, url, body, opts)
	return out, err
}

// Put issues a PUT request and decodes its response.
// @group Requests
//
// Example: typed PUT
//
//	type UpdateUser struct { Name string `json:"name"` }
//	type UpdateUserResponse struct { JSON UpdateUser `json:"json"` }
//
//	c := httpclient.New()
//	res, err := c.Put[UpdateUserResponse](context.Background(), "https://httpbin.org/put", UpdateUser{Name: "Ana"})
//	if err != nil {
//		return
//	}
//	fmt.Println(res.JSON.Name)
//	// Ana
func (c *Client) Put[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPut, url, body, opts)
	return out, err
}

// Patch issues a PATCH request and decodes its response.
// @group Requests
//
// Example: typed PATCH
//
//	type UpdateUser struct { Name string `json:"name"` }
//	type UpdateUserResponse struct { JSON UpdateUser `json:"json"` }
//
//	c := httpclient.New()
//	res, err := c.Patch[UpdateUserResponse](context.Background(), "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
//	if err != nil {
//		return
//	}
//	fmt.Println(res.JSON.Name)
//	// Ana
func (c *Client) Patch[Out any](ctx context.Context, url string, body any, opts ...Option) (Out, error) {
	out, _, err := do[Out](c, ctx, methodPatch, url, body, opts)
	return out, err
}

// Delete issues a DELETE request and decodes its response.
// @group Requests
//
// Example: typed DELETE
//
//	type DeleteResponse struct { URL string `json:"url"` }
//
//	c := httpclient.New()
//	res, err := c.Delete[DeleteResponse](context.Background(), "https://httpbin.org/delete")
//	if err != nil {
//		return
//	}
//	fmt.Println(res.URL)
//	// https://httpbin.org/delete
func (c *Client) Delete[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodDelete, url, nil, opts)
	return body, err
}

// Head issues a HEAD request and decodes its response using the established response contract.
// @group Requests
//
// Example: client HEAD request
//
//	c := httpclient.New()
//	_, err := c.Head[[]byte](context.Background(), "https://httpbin.org/get")
//	fmt.Println(err == nil)
//	// true
func (c *Client) Head[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodHead, url, nil, opts)
	return body, err
}

// Options issues an OPTIONS request and decodes its response.
// @group Requests
//
// Example: client OPTIONS request
//
//	c := httpclient.New()
//	_, err := c.Options[[]byte](context.Background(), "https://httpbin.org/get")
//	fmt.Println(err == nil)
//	// true
func (c *Client) Options[Out any](ctx context.Context, url string, opts ...Option) (Out, error) {
	body, _, err := do[Out](c, ctx, methodOptions, url, nil, opts)
	return body, err
}
