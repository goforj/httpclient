//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"net/http"
	"net/http/cookiejar"
	"net/url"
)

func main() {
	// CookieJar sets the cookie jar for the client.

	// Example: set cookie jar and seed cookies
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse("https://httpbin.org")
	jar.SetCookies(u, []*http.Cookie{
		{Name: "session", Value: "abc123"},
	})
	c := httpclient.New(httpclient.CookieJar(jar))
	res, _ := httpclient.Get[map[string]any](c, "https://httpbin.org/cookies")
	httpclient.Dump(res) // dumps map[string]any
	// #map[string]interface {} {
	//   cookies => #map[string]interface {} {
	//     session => "abc123" #string
	//   }
	// }
}
