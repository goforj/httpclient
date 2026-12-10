//go:build ignore
// +build ignore

package main

import "goforj.dev/httpclient"

func main() {
	// TLSFingerprintAndroid applies the Android TLS fingerprint preset.

	// Example: apply Android TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintAndroid())
}
