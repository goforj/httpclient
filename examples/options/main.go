//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// Options issues an OPTIONS request using the provided client.
	// It remains available for compatibility; new code can use Client.Options.

	// Example: OPTIONS request
	c := httpclient.New()
	_, err := httpclient.Options[string](c, "https://httpbin.org/get")
	if err != nil {
		return
	}
}
