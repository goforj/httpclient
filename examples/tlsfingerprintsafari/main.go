//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// TLSFingerprintSafari applies the Safari TLS fingerprint preset.

	// Example: apply Safari TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintSafari())
}
