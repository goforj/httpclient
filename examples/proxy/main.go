//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Proxy sets a proxy URL for the client.
	// Use a URL for a proxy you can reach.

	// Example: configure a proxy
	_ = httpclient.New(httpclient.Proxy("http://localhost:8080"))
}
