//go:build ignore
// +build ignore

package main

import "github.com/goforj/httpclient"

func main() {
	// TLSFingerprintEdge applies the Edge TLS fingerprint preset.

	// Example: apply Edge TLS fingerprint
	_ = httpclient.New(httpclient.TLSFingerprintEdge())
}
