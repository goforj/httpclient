//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprintChrome applies the Chrome TLS fingerprint preset.

	// Example: apply Chrome TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintChrome())
}
