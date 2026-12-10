//go:build ignore
// +build ignore

package main

import (
	"context"
	"goforj.dev/httpclient"
)

func main() {
	// Body sets the request body and infers JSON for structs and maps.

	// Example: send JSON body with inference
	type Payload struct {
		Name string `json:"name"`
	}

	c := httpclient.New()
	res, _ := c.Post[map[string]any](context.Background(), "https://httpbin.org/post", nil, httpclient.Body(Payload{Name: "Ana"}))
	httpclient.Dump(res)
	// #map[string]interface {} {
	//   json => #map[string]interface {} {
	//     name => "Ana" #string
	//   }
	// }
}
