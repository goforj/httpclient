//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// PutCtx issues a PUT request using the provided client and context.
	// It remains available for compatibility; new code can use Client.PutCtx.

	// Example: context-aware PUT
	type UpdateUser struct {
		Name string `json:"name"`
	}
	type UpdateUserResponse struct {
		JSON UpdateUser `json:"json"`
	}

	ctx := context.Background()
	c := httpclient.New()
	res, err := httpclient.PutCtx[UpdateUser, UpdateUserResponse](c, ctx, "https://httpbin.org/put", UpdateUser{Name: "Ana"})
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
