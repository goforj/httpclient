package httpclient

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/imroc/req/v3"
)

func debugServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
}

func TestDumpTo(t *testing.T) {
	buf := &bytes.Buffer{}
	srv := debugServer()
	defer srv.Close()

	c := New()
	_, err := Get[string](t.Context(), c, srv.URL, DumpTo(buf))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Fatalf("expected dump output")
	}
}

// TestDumpToFile checks that the response is dumped and the output can be removed.
func TestDumpToFile(t *testing.T) {
	srv := debugServer()
	defer srv.Close()

	path := filepath.Join(t.TempDir(), "dump.txt")
	c := New()
	_, err := Get[string](t.Context(), c, srv.URL, DumpToFile(path))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read dump: %v", err)
	}
	if !bytes.Contains(data, []byte("GET /")) || !bytes.Contains(data, []byte("ok")) {
		t.Fatalf("expected the request and response in the dump, got %q", data)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("remove closed dump file: %v", err)
	}
}

// TestDumpToFileInvalidPath verifies that setup failure stops the request.
func TestDumpToFileInvalidPath(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	path := filepath.Join(t.TempDir(), "missing", "dump.txt")
	_, err := Get[string](t.Context(), New(), server.URL, DumpToFile(path))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a missing directory error, got %v", err)
	}
	if count := requests.Load(); count != 0 {
		t.Fatalf("sent %d requests after dump setup failed", count)
	}
}

// TestDumpFileWriterMissingPath verifies that an unavailable destination reports the write failure.
func TestDumpFileWriterMissingPath(t *testing.T) {
	writer := dumpFileWriter(filepath.Join(t.TempDir(), "missing.txt"))
	n, err := writer.Write([]byte("test"))
	if n != 0 || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("write to missing dump file = (%d, %v)", n, err)
	}
}

func TestDumpAll(t *testing.T) {
	srv := debugServer()
	defer srv.Close()

	c := New(DumpAll())
	_, err := Get[string](t.Context(), c, srv.URL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
}

func TestDumpAndClientDump(t *testing.T) {
	srv := debugServer()
	defer srv.Close()

	req := req.C().R()
	EnableDump().applyRequest(req)
	req.SetURL(srv.URL)
	req.Method = http.MethodGet
	_, resp, err := Do[string](t.Context(), req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp == nil || resp.Dump() == "" {
		t.Fatalf("expected response dump")
	}
}

func TestWithDumpEachRequestTo(t *testing.T) {
	buf := &bytes.Buffer{}
	srv := debugServer()
	defer srv.Close()

	c := New(DumpEachRequestTo(buf))
	_, err := Get[string](t.Context(), c, srv.URL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if buf.Len() == 0 {
		t.Fatalf("expected dump output")
	}
}

func TestWithDumpEachRequestToNilAndRespNil(t *testing.T) {
	c := New(DumpEachRequestTo(nil))
	buf := &bytes.Buffer{}
	DumpEachRequestTo(buf).applyClient(c)

	clientVal := reflect.ValueOf(c.req).Elem()
	afterField := clientVal.FieldByName("afterResponse")
	afterField = reflect.NewAt(afterField.Type(), unsafe.Pointer(afterField.UnsafeAddr())).Elem()
	if afterField.Len() == 0 {
		t.Fatalf("expected afterResponse middleware")
	}
	mw := afterField.Index(afterField.Len() - 1).Interface().(req.ResponseMiddleware)
	if err := mw(c.req, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDumpEachRequestFunction(t *testing.T) {
	srv := debugServer()
	defer srv.Close()

	c := New(DumpEachRequest())
	_, err := Get[string](t.Context(), c, srv.URL)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
}

func TestTrace(t *testing.T) {
	r := req.C().R()
	Trace().applyRequest(r)
	traceField := reflect.ValueOf(r).Elem().FieldByName("trace")
	if traceField.IsNil() {
		t.Fatalf("expected trace to be enabled")
	}
}

func TestTraceAll(t *testing.T) {
	c := New(TraceAll())
	traceField := reflect.ValueOf(c.req).Elem().FieldByName("trace")
	if !traceField.Bool() {
		t.Fatalf("expected trace to be enabled")
	}
}
