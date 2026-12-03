//go:build ignore
// +build ignore

package main

import (
	"github.com/goforj/httpclient"
	"net/http"
)

func main() {
	// ProxyFunc selects a proxy for each request.
	// Pass http.ProxyFromEnvironment to use the HTTP proxy settings in the environment.

	// Example: configure a proxy function
	_ = httpclient.New(httpclient.ProxyFunc(http.ProxyFromEnvironment))
}
