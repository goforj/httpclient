//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprintIOS applies the iOS TLS fingerprint preset.

	// Example: apply iOS TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintIOS())
}
