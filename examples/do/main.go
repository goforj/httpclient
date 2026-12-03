//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
	"net/http"
)

func main() {
	// Do executes a pre-configured req request and returns the decoded body and response.
	// The caller context controls cancellation and deadlines. Values added to the request during setup remain available.

	// Example: advanced request with response access
	r := req.C().R().SetHeader("X-Trace", "1")
	r.SetURL("https://httpbin.org/headers")
	r.Method = http.MethodGet

	res, rawResp, err := httpclient.Do[map[string]any](context.Background(), r)
	if err != nil {
		return
	}
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     X-Trace => "1" #string
	//   }
	// }
	println(rawResp.StatusCode)
}
