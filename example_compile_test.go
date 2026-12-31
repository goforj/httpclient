package httpclient

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestExamples checks the output of every local program. The GitHub example
// only needs to compile so the test suite works without network access.
func TestExamples(t *testing.T) {
	want := map[string]string{
		"client_captureresponse": "200 24",
		"client_get":             "shipped",
		"client_gzip":            "gzip",
		"client_paginate":        "Alice\nBob",
		"client_post":            "42",
		"client_query":           "https://api.example.test/orders?state=paid&page=2",
		"client_retrycondition":  "shipped after 2 attempts",
		"client_send":            "304",
		"client_trace":           "ready true",
		"httperror_error":        "404",
		"new":                    "0",
		"testing":                "shipped after 2 requests (Bearer test-token)",
	}
	entries, err := os.ReadDir("examples")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		path := filepath.Join("examples", name, "main.go")
		expected, ok := want[name]
		delete(want, name)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if name == "quick-start" {
				cmd := exec.CommandContext(t.Context(), "go", "build", "-o", filepath.Join(t.TempDir(), "example"), path)
				if data, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %s", err, data)
				}
				return
			}
			if !ok {
				t.Fatal("missing expected output")
			}
			data, err := exec.CommandContext(t.Context(), "go", "run", path).CombinedOutput()
			if err != nil {
				t.Fatalf("%v: %s", err, data)
			}
			if got := strings.TrimSpace(string(data)); got != expected {
				t.Fatalf("got %q, want %q", got, expected)
			}
		})
	}
	if len(want) > 0 {
		t.Fatalf("missing generated examples: %v", want)
	}
}
