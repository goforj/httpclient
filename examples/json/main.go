//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// JSON forces JSON encoding for the request body (even when inference might choose differently).

	// Example: force JSON body
	type Payload struct {
		Name string `json:"name"`
	}

	c := httpclient.New()
	res, _ := httpclient.Post[any, map[string]any](context.Background(), c, "https://httpbin.org/post", nil, httpclient.JSON(Payload{Name: "Ana"}))
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   json => #map[string]interface {} {
	//     name => "Ana" #string
	//   }
	// }
}
