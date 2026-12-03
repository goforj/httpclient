//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"github.com/goforj/httpclient"
	"log"
	"time"
)

func main() {
	// TraceAll collects network timings for each request on the client.

	// Example: read DNS, TLS, and response timings
	client := httpclient.New(httpclient.TraceAll())
	resp, err := client.Req().R().Get("https://httpbin.org/base64/aGVsbG8=")
	if err != nil {
		log.Fatal(err)
	}
	timing := resp.TraceInfo()
	fmt.Printf("DNS %s, TLS %s, first byte %s, total %s\n",
		timing.DNSLookupTime.Round(time.Millisecond), timing.TLSHandshakeTime.Round(time.Millisecond),
		timing.FirstResponseTime.Round(time.Millisecond), timing.TotalTime.Round(time.Millisecond))
	// DNS 67ms, TLS 49ms, first byte 34ms, total 186ms
}
