//go:build ignore
// +build ignore

package main

import (
	"goforj.dev/httpclient"
	"time"
)

func main() {
	// RetryFixedInterval sets the delay between retry attempts.

	// Example: wait 200ms between retries
	_ = httpclient.New(httpclient.RetryCount(2).RetryFixedInterval(200 * time.Millisecond))
}
