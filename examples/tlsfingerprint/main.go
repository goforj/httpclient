//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprint applies a TLS fingerprint preset.

	// Example: apply a TLS fingerprint preset
	_ = httpclient.New(httpclient.TLSFingerprint(httpclient.TLSFingerprintChromeKind))
}
