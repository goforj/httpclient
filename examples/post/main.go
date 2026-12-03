//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Post issues a POST request using the provided client.
	// Client.Post offers the same operation as a method.

	// Example: typed POST
	type CreateUser struct {
		Name string `json:"name"`
	}
	type CreateUserResponse struct {
		JSON CreateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := httpclient.Post[CreateUser, CreateUserResponse](context.Background(), c, "https://httpbin.org/post", CreateUser{Name: "Ana"})
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps CreateUserResponse
	// #CreateUserResponse {
	//   JSON => #CreateUser {
	//     Name => "Ana" #string
	//   }
	// }
}
