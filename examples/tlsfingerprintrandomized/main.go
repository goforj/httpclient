//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// TLSFingerprintRandomized applies a randomized TLS fingerprint preset.

	// Example: apply randomized TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintRandomized())
}
