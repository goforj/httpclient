//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// Body sets the request body and infers JSON for structs and maps.

	// Example: send JSON body with inference
	type Payload struct {
		Name string `json:"name"`
	}

	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.Body(Payload{Name: "Ana"}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   json => #map[string]interface {} {
	//     name => "Ana" #string
	//   }
	// }
}
