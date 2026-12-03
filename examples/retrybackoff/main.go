//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"time"
)

func main() {
	// RetryBackoff sets a capped exponential backoff with jitter between retry attempts.

	// Example: configure backoff
	_ = httpclient.New(httpclient.RetryCount(2).RetryBackoff(100*time.Millisecond, 2*time.Second))
}
