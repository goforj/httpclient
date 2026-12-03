//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Put issues a PUT request and decodes its response.

	// Example: typed PUT
	type UpdateUser struct {
		Name string `json:"name"`
	}
	type UpdateUserResponse struct {
		JSON UpdateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := c.Put[UpdateUserResponse](context.Background(), "https://httpbin.org/put", UpdateUser{Name: "Ana"})
	if err != nil {
		panic(err)
	}
	httpclient.Dump(res)
	// #main.UpdateUserResponse {
	//   +JSON   => #main.UpdateUser {
	//     +Name => "Ana" #string
	//   }
	// }
}
