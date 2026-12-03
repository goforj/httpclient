//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprintRandomized applies a randomized TLS fingerprint preset.

	// Example: apply randomized TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintRandomized())
}
