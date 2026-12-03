//go:build ignore
// +build ignore

package main

import (
	"context"
	"github.com/goforj/httpclient"
)

func main() {
	// AsFirefox applies the Firefox browser profile (headers including User-Agent, TLS, and HTTP/2 behavior).

	// Example: use a Firefox profile
	c := httpclient.New(httpclient.AsFirefox())
	res, _ := httpclient.Get[map[string]any](context.Background(), c, "https://httpbin.org/headers")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   headers => #map[string]interface {} {
	//     User-Agent => "<user-agent>" #string
	//   }
	// }
}
