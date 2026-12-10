//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// TLSFingerprintFirefox applies the Firefox TLS fingerprint preset.

	// Example: apply Firefox TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintFirefox())
}
