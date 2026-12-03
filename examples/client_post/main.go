//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"log"
)

func main() {
	// Post issues a POST request and decodes its response.

	// Example: typed POST
	type CreateUser struct {
		Name string `json:"name"`
	}
	type CreateUserResponse struct {
		JSON CreateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := c.Post[CreateUserResponse](context.Background(), "https://httpbin.org/post", CreateUser{Name: "Ana"})
	if err != nil {
		log.Fatal(err)
	}
	httpclient.Dump(res)
	// #main.CreateUserResponse {
	//   +JSON   => #main.CreateUser {
	//     +Name => "Ana" #string
	//   }
	// }
}
