package httpclient

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAuthHeaders checks the scheme used by custom authorization protocols.
func TestAuthHeaders(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New()
	_, err := c.Auth("Token", "abc123").Get[string](t.Context(), srv.URL)
	if err != nil {
		t.Fatalf("auth request failed: %v", err)
	}
	if gotAuth != "Token abc123" {
		t.Fatalf("auth header = %q", gotAuth)
	}
}

// TestBearerAndBasic verifies per-request credentials on a shared client.
func TestBearerAndBasic(t *testing.T) {
	var auths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auths = append(auths, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := New()
	_, err := c.Bearer("token").Get[string](t.Context(), srv.URL)
	if err != nil {
		t.Fatalf("bearer request failed: %v", err)
	}
	_, err = c.Basic("user", "pass").Get[string](t.Context(), srv.URL)
	if err != nil {
		t.Fatalf("basic request failed: %v", err)
	}
	if len(auths) != 2 {
		t.Fatalf("auths len = %d", len(auths))
	}
	if auths[0] != "Bearer token" {
		t.Fatalf("bearer header = %q", auths[0])
	}
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass"))
	if auths[1] != wantBasic {
		t.Fatalf("basic header = %q", auths[1])
	}
}
