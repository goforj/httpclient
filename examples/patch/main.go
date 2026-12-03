//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Patch issues a PATCH request using the provided client.
	// It remains available for compatibility; new code can use Client.Patch.

	// Example: typed PATCH
	type UpdateUser struct {
		Name string `json:"name"`
	}
	type UpdateUserResponse struct {
		JSON UpdateUser `json:"json"`
	}

	c := httpclient.New()
	res, err := httpclient.Patch[UpdateUser, UpdateUserResponse](c, "https://httpbin.org/patch", UpdateUser{Name: "Ana"})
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
