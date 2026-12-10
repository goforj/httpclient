//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// AsSafari applies the Safari browser profile (headers including User-Agent, TLS, and HTTP/2 behavior).

	// Example: use a Safari profile
	_ = httpclient.New(httpclient.AsSafari())
}
