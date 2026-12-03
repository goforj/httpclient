//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"github.com/imroc/req/v3"
	"time"
)

func main() {
	// RetryInterval sets a function that computes the delay before each retry.

	// Example: increase the delay with each retry
	_ = httpclient.New(httpclient.RetryCount(2).RetryInterval(func(_ *req.Response, attempt int) time.Duration {
		return time.Duration(attempt) * 100 * time.Millisecond
	}))
}
