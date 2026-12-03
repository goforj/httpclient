//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// Retry applies a custom retry configuration to the client.
	// Defaults remain in effect unless the callback modifies them.

	// Example: configure client retry
	_ = httpclient.New(httpclient.Retry(func(rc *req.Client) {
		rc.SetCommonRetryCount(2)
	}))
}
