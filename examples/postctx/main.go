//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// PostCtx issues a POST request using the provided client and context.
	// It remains available for compatibility; new code can use Client.PostCtx.

	// Example: context-aware POST
	type CreateUser struct {
		Name string `json:"name"`
	}
	type CreateUserResponse struct {
		JSON CreateUser `json:"json"`
	}

	ctx := context.Background()
	c := httpclient.New()
	res, err := httpclient.PostCtx[CreateUser, CreateUserResponse](c, ctx, "https://httpbin.org/post", CreateUser{Name: "Ana"})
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
