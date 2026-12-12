package httpclient

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"sync"
	"time"
)

// Trace records the last attempt through response headers, including redirects.
// DNS, TLS and Reused describe the final connection. FirstByte measures from
// the start of the attempt to the first byte of the final response.
type Trace struct {
	DNS, TLS, FirstByte, Total time.Duration
	Reused                     bool
}

// Trace saves a snapshot when the request returns. Each concurrent call needs its own destination.
// @group Diagnostics
//
// Example:
//
//	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//	    fmt.Fprint(w, "ready")
//	}))
//	defer server.Close()
//	var trace httpclient.Trace
//	body, err := httpclient.New().Trace(&trace).Get[string](context.Background(), server.URL)
//	if err != nil { log.Fatal(err) }
//	fmt.Println(body, trace.Total >= trace.FirstByte)
//	// ready true
func (c Client) Trace(dst *Trace) *Client {
	c.trace = dst
	return &c
}

// DumpTo logs each attempt's method, host, escaped path, status and content headers.
// Paths may contain sensitive data. Queries, credentials and bodies are omitted.
// Writes are best effort. Shared writers must support concurrent use.
// @group Diagnostics
func (c Client) DumpTo(w io.Writer) *Client {
	c.dump = w
	return &c
}

// attempt keeps diagnostics off the ordinary request path.
func (c *Client) attempt(req *http.Request) (*http.Response, error) {
	if c.dump == nil && c.trace == nil {
		return c.dispatch(req)
	}
	if c.dump != nil {
		fmt.Fprintf(c.dump, "> %s %s%s\n", req.Method, req.URL.Host, req.URL.EscapedPath())
		dumpContent(c.dump, ">", req.Header)
	}
	var finish func()
	if c.trace != nil {
		req, finish = traceRequest(req, c.trace)
	}
	resp, err := c.dispatch(req)
	if finish != nil {
		finish()
	}
	if c.dump != nil {
		if resp != nil {
			fmt.Fprintf(c.dump, "< %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))
			dumpContent(c.dump, "<", resp.Header)
		} else {
			fmt.Fprintln(c.dump, "< request failed")
		}
	}
	return resp, err
}

// dumpContent limits diagnostics to known representation headers.
func dumpContent(w io.Writer, prefix string, h http.Header) {
	for _, key := range []string{"Content-Type", "Content-Length", "Content-Encoding"} {
		if value := h.Get(key); value != "" {
			fmt.Fprintf(w, "%s %s: %s\n", prefix, key, value)
		}
	}
}

// traceRequest isolates callbacks that may run concurrently or after Do returns.
func traceRequest(req *http.Request, dst *Trace) (*http.Request, func()) {
	var mu sync.Mutex
	var dns, handshake time.Time
	var result Trace
	start := time.Now()
	hooks := &httptrace.ClientTrace{
		GetConn: func(string) {
			mu.Lock()
			result = Trace{}
			dns, handshake = time.Time{}, time.Time{}
			mu.Unlock()
		},
		DNSStart: func(httptrace.DNSStartInfo) { mu.Lock(); dns = time.Now(); mu.Unlock() },
		DNSDone: func(httptrace.DNSDoneInfo) {
			mu.Lock()
			if !dns.IsZero() {
				result.DNS += time.Since(dns)
			}
			mu.Unlock()
		},
		TLSHandshakeStart: func() { mu.Lock(); handshake = time.Now(); mu.Unlock() },
		TLSHandshakeDone: func(tls.ConnectionState, error) {
			mu.Lock()
			if !handshake.IsZero() {
				result.TLS += time.Since(handshake)
			}
			mu.Unlock()
		},
		GotConn: func(info httptrace.GotConnInfo) { mu.Lock(); result.Reused = info.Reused; mu.Unlock() },
		GotFirstResponseByte: func() {
			mu.Lock()
			if result.FirstByte == 0 {
				result.FirstByte = time.Since(start)
			}
			mu.Unlock()
		},
	}
	return req.WithContext(httptrace.WithClientTrace(req.Context(), hooks)), func() {
		mu.Lock()
		result.Total = time.Since(start)
		*dst = result
		mu.Unlock()
	}
}
