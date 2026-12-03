//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// RetryCount sets the maximum number of retries after the first attempt.
	// It defaults to zero. With retries enabled, the default policy retries transport errors with a fixed 100ms delay.

	// Example: allow up to two retries
	_ = httpclient.New(httpclient.RetryCount(2))
}
