//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"time"
)

func main() {
	// New creates a reusable client with optional defaults for each request.

	// Example: configure a base URL and timeout
	_ = httpclient.New(
		httpclient.BaseURL("https://api.github.com"),
		httpclient.Timeout(5*time.Second),
	)
}
