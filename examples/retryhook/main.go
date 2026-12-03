//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
)

func main() {
	// RetryHook registers a callback that runs before each retry attempt.

	// Example: log the error before a retry
	_ = httpclient.New(httpclient.RetryCount(2).RetryHook(func(_ *req.Response, err error) {
		fmt.Printf("retrying after %v\n", err)
	}))
}
