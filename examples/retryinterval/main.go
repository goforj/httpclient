//go:build ignore
// +build ignore

package main

import (
	"github.com/imroc/req/v3"
	"goforj.dev/httpclient"
	"time"
)

func main() {
	// RetryInterval sets a function that computes the delay before each retry.

	// Example: increase the delay with each retry
	_ = httpclient.New(httpclient.RetryCount(2).RetryInterval(func(_ *req.Response, attempt int) time.Duration {
		return time.Duration(attempt) * 100 * time.Millisecond
	}))
}
