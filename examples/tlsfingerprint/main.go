//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// TLSFingerprint applies a TLS fingerprint preset.

	// Example: apply a TLS fingerprint preset
	_ = httpclient.New(httpclient.TLSFingerprint(httpclient.TLSFingerprintChromeKind))
}
