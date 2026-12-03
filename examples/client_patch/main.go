//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Patch issues a PATCH request and decodes its response.

	// Example: typed PATCH
	type UpdateUser struct {
		Name string `json:"name"`
	}
	type UpdateUserResponse struct {
		JSON UpdateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := c.Patch[UpdateUserResponse](context.Background(), "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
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
