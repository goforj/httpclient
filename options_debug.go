package httpclient

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/imroc/req/v3"
)

// EnableDump buffers a single request and response in memory.
// Read the buffered output with the underlying req response's Dump method.
// @group Debugging
//
// Example: print a buffered dump
//
//	client := httpclient.New()
//	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=",
//		httpclient.EnableDump(),
//		httpclient.Before(func(r *req.Request) {
//			r.OnAfterResponse(func(_ *req.Client, resp *req.Response) error {
//				fmt.Print(resp.Dump())
//				return nil
//			})
//		}),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
func EnableDump() OptionBuilder {
	return OptionBuilder{}.EnableDump()
}

func (b OptionBuilder) EnableDump() OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.EnableDump()
	}))
}

// DumpTo writes a single request and response to the given writer.
// @group Debugging
//
// Example: print one request and response
//
//	client := httpclient.New()
//	_, err := client.Get[string](context.Background(),
//		"https://httpbin.org/base64/aGVsbG8=",
//		httpclient.DumpTo(os.Stdout),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
//	// :authority: httpbin.org
//	// :method: GET
//	// :path: /base64/aGVsbG8=
//	// :scheme: https
//	// user-agent: httpclient (https://github.com/goforj/httpclient)
//	// accept-encoding: gzip
//	//
//	// :status: 200
//	// access-control-allow-credentials: true
//	// access-control-allow-origin: *
//	// access-control-expose-headers: Retry-After, RateLimit, RateLimit-Policy, WWW-Authenticate
//	// content-length: 5
//	// content-type: text/plain; charset=utf-8
//	// x-content-type-options: nosniff
//	// date: Thu, 03 Dec 2026 09:18:35 GMT
//	//
//	// hello
func DumpTo(output io.Writer) OptionBuilder {
	return OptionBuilder{}.DumpTo(output)
}

func (b OptionBuilder) DumpTo(output io.Writer) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.EnableDumpTo(output)
	}))
}

// DumpToFile enables req's request-level dump output to a file path.
// @group Debugging
//
// Applies to individual requests only.
// Example: dump to a file
//
//	c := httpclient.New()
//	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid", httpclient.DumpToFile("httpclient.dump"))
//	httpclient.Dump(res)
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
func DumpToFile(filename string) OptionBuilder {
	return OptionBuilder{}.DumpToFile(filename)
}

// DumpToFile configures file output for one request and releases the file after each write.
// @group Debugging
func (b OptionBuilder) DumpToFile(filename string) OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		file, err := os.Create(filename)
		if file != nil {
			err = file.Close()
		}
		if err != nil {
			r.SetContext(context.WithValue(r.Context(), dumpFileErrorKey{}, err))
			return
		}
		r.EnableDumpTo(dumpFileWriter(filename))
	}))
}

type dumpFileErrorKey struct{}

// dumpFileWriter appends dump chunks without holding a file open between writes.
type dumpFileWriter string

// Write closes the file after each chunk because a caller may read a streamed response later.
func (path dumpFileWriter) Write(data []byte) (int, error) {
	file, err := os.OpenFile(string(path), os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return 0, err
	}
	written, err := file.Write(data)
	return written, errors.Join(err, file.Close())
}

// DumpAll prints the request and response for every call made by a client.
// @group Debugging
//
// Example: print all calls made by the client
//
//	client := httpclient.New(httpclient.DumpAll())
//	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=")
//	if err != nil {
//		log.Fatal(err)
//	}
func DumpAll() OptionBuilder {
	return OptionBuilder{}.DumpAll()
}

func (b OptionBuilder) DumpAll() OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.EnableDumpAll()
	}))
}

// DumpEachRequest buffers a dump for each request on the client.
// Read each buffered dump with the underlying req response's Dump method.
// @group Debugging
//
// Example: print a buffered response dump
//
//	client := httpclient.New(httpclient.DumpEachRequest())
//	resp, err := client.Req().R().Get("https://httpbin.org/base64/aGVsbG8=")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Print(resp.Dump())
func DumpEachRequest() OptionBuilder {
	return OptionBuilder{}.DumpEachRequest()
}

func (b OptionBuilder) DumpEachRequest() OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.EnableDumpEachRequest()
	}))
}

// DumpEachRequestTo enables request-level dumps for each request and writes them to the provided output.
// @group Debugging
//
// Applies to the client configuration only.
// Example: dump each request to a buffer
//
//	var buf bytes.Buffer
//	c := httpclient.New(httpclient.DumpEachRequestTo(&buf))
//	res, _ := c.Get[map[string]any](context.Background(), "https://httpbin.org/uuid")
//	httpclient.Dump(res)
//	// #map[string]interface {} {
//	//   uuid => "<uuid>" #string
//	// }
//	_ = buf.String()
func DumpEachRequestTo(output io.Writer) OptionBuilder {
	return OptionBuilder{}.DumpEachRequestTo(output)
}

func (b OptionBuilder) DumpEachRequestTo(output io.Writer) OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		if output == nil {
			return
		}
		c.req.EnableDumpEachRequest()
		c.req.OnAfterResponse(func(_ *req.Client, resp *req.Response) error {
			if resp == nil {
				return nil
			}
			_, _ = output.Write([]byte(resp.Dump()))
			return nil
		})
	}))
}

// Trace collects network timings for a single request.
// @group Debugging
//
// Example: read the timing of one request
//
//	client := httpclient.New()
//	var request *req.Request
//	_, err := client.Get[string](context.Background(), "https://httpbin.org/base64/aGVsbG8=",
//		httpclient.Trace(),
//		httpclient.Before(func(r *req.Request) {
//			request = r
//		}),
//	)
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println("Total:", request.TraceInfo().TotalTime.Round(time.Millisecond))
//	// Total: 124ms
func Trace() OptionBuilder {
	return OptionBuilder{}.Trace()
}

func (b OptionBuilder) Trace() OptionBuilder {
	return b.add(requestOnly(func(r *req.Request) {
		r.EnableTrace()
	}))
}

// TraceAll collects network timings for each request on the client.
// @group Debugging
//
// Example: read DNS, TLS, and response timings
//
//	client := httpclient.New(httpclient.TraceAll())
//	resp, err := client.Req().R().Get("https://httpbin.org/base64/aGVsbG8=")
//	if err != nil {
//		log.Fatal(err)
//	}
//	timing := resp.TraceInfo()
//	fmt.Printf("DNS %s, TLS %s, first byte %s, total %s\n",
//		timing.DNSLookupTime.Round(time.Millisecond), timing.TLSHandshakeTime.Round(time.Millisecond),
//		timing.FirstResponseTime.Round(time.Millisecond), timing.TotalTime.Round(time.Millisecond))
//	// DNS 67ms, TLS 49ms, first byte 34ms, total 186ms
func TraceAll() OptionBuilder {
	return OptionBuilder{}.TraceAll()
}

func (b OptionBuilder) TraceAll() OptionBuilder {
	return b.add(clientOnly(func(c *Client) {
		c.req.EnableTraceAll()
	}))
}
