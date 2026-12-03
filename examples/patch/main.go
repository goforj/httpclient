//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Patch issues a PATCH request using the provided client.
	// Client.Patch offers the same operation as a method.

	// Example: typed PATCH
	type UpdateUser struct {
		Name string `json:"name"`
	}
	type UpdateUserResponse struct {
		JSON UpdateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := httpclient.Patch[UpdateUser, UpdateUserResponse](context.Background(), c, "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps UpdateUserResponse
	// #UpdateUserResponse {
	//   JSON => #UpdateUser {
	//     Name => "Ana" #string
	//   }
	// }
}
