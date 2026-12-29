package httpclient

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"
)

// TestTraceAndDump checks diagnostics against TLS, connection reuse and an existing caller trace.
func TestTraceAndDump(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.Header().Set("Set-Cookie", "secret")
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "secret")
	}))
	defer server.Close()
	var log bytes.Buffer
	var timing Trace
	var calls atomic.Int32
	ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { calls.Add(1) }})
	client := New().Transport(server.Client().Transport).Bearer("secret").Header("X-Key", "secret").Trace(&timing).DumpTo(&log)
	for i := 0; i < 2; i++ {
		got, err := client.Post[string](ctx, server.URL+"/test?secret", "secret")
		if err != nil || got != "secret" || timing.Total < timing.FirstByte || timing.Reused != (i == 1) || (timing.Reused && timing.TLS != 0) {
			t.Fatalf("attempt %d: %q %+v %v", i, got, timing, err)
		}
	}
	if calls.Load() != 2 || strings.Contains(log.String(), "secret") || !strings.Contains(log.String(), "/test") || strings.Count(log.String(), "< 200 OK") != 2 || !strings.Contains(log.String(), "Content-Type: text/plain") {
		t.Fatal(log.String())
	}
}

// TestGzipReplay verifies compressed JSON survives retries and gzip responses decode normally.
func TestGzipReplay(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") != "gzip" || r.Header.Get("Content-Type") != "application/json" {
			t.Error(r.Header)
		}
		z, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		defer z.Close()
		data, err := io.ReadAll(z)
		if err != nil || string(data) != `{"count":3}` {
			t.Errorf("%s %v", data, err)
		}
		if attempts.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		out := gzip.NewWriter(w)
		fmt.Fprint(out, "accepted")
		out.Close()
	}))
	defer server.Close()
	var log bytes.Buffer
	got, err := New().DumpTo(&log).Gzip().RetryCount(1).RetryFixedInterval(0).RetryCondition(func(resp *http.Response, err error) bool { return err == nil && resp.StatusCode == 503 }).Post[string](t.Context(), server.URL, map[string]int{"count": 3})
	if err != nil || got != "accepted" || attempts.Load() != 2 || strings.Count(log.String(), "> POST") != 2 {
		t.Fatalf("%s %v %s", got, err, log.String())
	}
}

// TestMultipartUpload verifies filenames, repeated parts, form fields and optional compression.
func TestMultipartUpload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "image.png")
	if err := os.WriteFile(path, []byte("pixels"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Encoding") == "gzip" {
			z, err := gzip.NewReader(r.Body)
			if err != nil {
				t.Error(err)
				return
			}
			defer z.Close()
			r.Body = z
		}
		if err := r.ParseMultipartForm(1024); err != nil {
			t.Error(err)
			return
		}
		if r.FormValue("name") != "Ada" || len(r.MultipartForm.File["photos"]) != 2 {
			t.Error(r.MultipartForm)
			return
		}
		for _, file := range r.MultipartForm.File["photos"] {
			f, err := file.Open()
			if err != nil {
				t.Error(err)
				return
			}
			data, err := io.ReadAll(f)
			f.Close()
			if err != nil || string(data) != "pixels" || file.Filename != "image.png" {
				t.Errorf("%s %s %v", file.Filename, data, err)
			}
		}
		fmt.Fprint(w, "uploaded")
	}))
	defer server.Close()
	base := New().Form(map[string]string{"name": "Ada"}).File("photos", path).File("photos", path)
	for _, client := range []*Client{base, base.Gzip()} {
		got, err := client.Post[string](t.Context(), server.URL, nil)
		if err != nil || got != "uploaded" {
			t.Fatalf("%s %v", got, err)
		}
	}
}

// TestUploadErrors checks body conflicts and propagation of filesystem and stream errors.
func TestUploadErrors(t *testing.T) {
	var log bytes.Buffer
	client := New().DumpTo(&log).Transport(benchmarkRoundTripper(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		_, err := io.Copy(io.Discard, r.Body)
		return nil, err
	}))
	const target = "https://example.test/?secret"
	missing := client.File("file", filepath.Join(t.TempDir(), "missing"))
	if _, err := missing.Post[string](t.Context(), target, "bad"); err == nil || log.Len() != 0 {
		t.Fatal(err, log.String())
	}
	if _, err := missing.Post[string](t.Context(), target, nil); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	source, writer := io.Pipe()
	writer.CloseWithError(io.ErrUnexpectedEOF)
	if _, err := client.Gzip().Post[string](t.Context(), target, source); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
	if strings.Contains(log.String(), "secret") || strings.Count(log.String(), "< request failed") != 2 {
		t.Fatal(log.String())
	}
}

// TestTraceSnapshot verifies late transport callbacks cannot modify a completed trace.
func TestTraceSnapshot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var hooks *httptrace.ClientTrace
		var timing Trace
		client := New().Trace(&timing).Transport(benchmarkRoundTripper(func(r *http.Request) (*http.Response, error) {
			hooks = httptrace.ContextClientTrace(r.Context())
			hooks.DNSStart(httptrace.DNSStartInfo{Host: r.URL.Host})
			time.Sleep(time.Millisecond)
			hooks.DNSDone(httptrace.DNSDoneInfo{})
			hooks.TLSHandshakeStart()
			time.Sleep(2 * time.Millisecond)
			hooks.TLSHandshakeDone(tls.ConnectionState{}, nil)
			time.Sleep(4 * time.Millisecond)
			hooks.GotFirstResponseByte()
			time.Sleep(time.Millisecond)
			return nil, io.ErrUnexpectedEOF
		}))
		_, err := client.Get[string](t.Context(), "https://example.test")
		want := Trace{DNS: time.Millisecond, TLS: 2 * time.Millisecond, FirstByte: 7 * time.Millisecond, Total: 8 * time.Millisecond}
		if !errors.Is(err, io.ErrUnexpectedEOF) || timing != want {
			t.Fatalf("%+v %v", timing, err)
		}
		snapshot := timing
		hooks.GotConn(httptrace.GotConnInfo{Reused: true})
		hooks.GotFirstResponseByte()
		if timing != snapshot {
			t.Fatalf("late events changed %+v to %+v", snapshot, timing)
		}
	})
}

// TestInvalidCompressedRequest checks that a rejected request releases its streaming source.
func TestInvalidCompressedRequest(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	_, err := New().Gzip().Body(reader).Send(t.Context(), "invalid method", "https://example.test")
	if err == nil {
		t.Fatal("accepted invalid method")
	}
	if _, err := writer.Write([]byte("data")); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

// TestEarlyUploadResponse distinguishes a premature success from a useful rejection.
func TestEarlyUploadResponse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(path, []byte("payload"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, code := range []int{200, 413} {
		client := New().Transport(benchmarkRoundTripper(func(req *http.Request) (*http.Response, error) {
			defer req.Body.Close()
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader("rejected"))}, nil
		}))
		for _, c := range []*Client{client.File("data", path).File("more", path+".missing"), client.Gzip().Body(io.NopCloser(strings.NewReader("payload")))} {
			_, err := c.Post[string](t.Context(), "https://example.test", nil)
			if code == 200 {
				if err == nil || !strings.Contains(err.Error(), "before upload completed") {
					t.Fatal(err)
				}
			} else {
				var status *HTTPError
				if !errors.As(err, &status) || status.StatusCode != 413 || string(status.Body) != "rejected" {
					t.Fatal(err)
				}
			}
		}
	}
}

// TestMultipartWriteFailure checks propagation when the receiver stops reading
// before either a text field or a file part reaches the transport.
func TestMultipartWriteFailure(t *testing.T) {
	for _, fields := range []url.Values{nil, {"name": {"Ada"}}} {
		reader, writer := io.Pipe()
		reader.Close()
		err := New().File("attachment", "go.mod").writeForm(multipart.NewWriter(writer), fields)
		writer.Close()
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Fatalf("fields %v: %v", fields, err)
		}
	}
}

// TestUploadReadError checks that a successful response cannot hide a failed source.
func TestUploadReadError(t *testing.T) {
	sourceErr := errors.New("source read failed")
	for _, code := range []int{http.StatusOK, http.StatusRequestEntityTooLarge} {
		client := New().Transport(benchmarkRoundTripper(func(req *http.Request) (*http.Response, error) {
			defer req.Body.Close()
			if data, err := io.ReadAll(req.Body); string(data) != "partial" || !errors.Is(err, sourceErr) {
				t.Fatalf("read %q, %v", data, err)
			}
			return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader("response"))}, nil
		}))
		source := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(sourceErr))
		_, err := client.Post[string](t.Context(), "https://example.test", source)
		if code == http.StatusOK {
			if !errors.Is(err, sourceErr) {
				t.Errorf("got %v, want source error", err)
			}
		} else {
			var status *HTTPError
			if !errors.As(err, &status) || status.StatusCode != code {
				t.Errorf("got %v, want HTTP %d", err, code)
			}
		}
	}
}
