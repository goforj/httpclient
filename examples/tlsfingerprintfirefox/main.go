//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprintFirefox applies the Firefox TLS fingerprint preset.

	// Example: apply Firefox TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintFirefox())
}
