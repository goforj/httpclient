package httpclienttest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// TestJSONFixture verifies that JSON configures the body, headers, and default status together.
func TestJSONFixture(t *testing.T) {
	response := JSON(t, map[string]int{"quantity": 2})
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/json" || string(response.Body) != `{"quantity":2}` {
		t.Fatalf("response = %+v", response)
	}
}

// TestJSONFixtureRejectsUnsupportedValues verifies an encoding error fails fixture setup.
func TestJSONFixtureRejectsUnsupportedValues(t *testing.T) {
	var failure assertionRecorder
	JSON(&failure, make(chan int))
	if len(failure.messages) != 1 || !strings.Contains(failure.messages[0], "cannot encode JSON fixture of type chan int") {
		t.Fatalf("fixture failures = %q, want one JSON encoding error", failure.messages)
	}
}

// TestRequestAssertions verifies success and failure through each assertion method.
func TestRequestAssertions(t *testing.T) {
	var transport Transport
	transport.Respond(http.MethodPost, "/orders", JSON(t, map[string]int{"id": 42}))
	client := &http.Client{Transport: &transport}
	response, err := client.Post("https://api.example.test/orders", "application/json", strings.NewReader(`{"quantity":2}`))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	isOrder := func(request Request) bool {
		return request.Method == http.MethodPost &&
			request.URL == "https://api.example.test/orders" &&
			request.Header.Get("Content-Type") == "application/json" &&
			string(request.Body) == `{"quantity":2}`
	}
	isDelete := func(request Request) bool { return request.Method == http.MethodDelete }
	transport.AssertSent(t, isOrder)
	transport.AssertNotSent(t, isDelete)
	transport.AssertSentCount(t, 1)

	var failures assertionRecorder
	transport.AssertSent(&failures, isDelete)
	transport.AssertNotSent(&failures, isOrder)
	transport.AssertSentCount(&failures, 0)
	want := []string{
		"httpclienttest: expected a matching request among 1 recorded requests",
		"httpclienttest: unexpected matching request 1 (POST)",
		"httpclienttest: sent 1 requests, want 0",
	}
	if len(failures.messages) != len(want) {
		t.Fatalf("assertion failures = %q, want %q", failures.messages, want)
	}
	for i, message := range failures.messages {
		if message != want[i] {
			t.Errorf("assertion failure = %q, want %q", message, want[i])
		}
	}
}

// assertionRecorder captures failures without failing the enclosing test.
type assertionRecorder struct {
	testing.TB
	messages []string
}

// Helper satisfies the assertion helpers' call-site marker.
func (*assertionRecorder) Helper() {}

// Errorf records an assertion failure.
func (recorder *assertionRecorder) Errorf(format string, args ...any) {
	recorder.messages = append(recorder.messages, fmt.Sprintf(format, args...))
}

// Fatalf records a fixture setup failure for inspection.
func (recorder *assertionRecorder) Fatalf(format string, args ...any) {
	recorder.Errorf(format, args...)
}

// TestAssertDone distinguishes rejected requests from scripted transport errors.
func TestAssertDone(t *testing.T) {
	var transport Transport
	transport.AssertDone(t)
	transport.Respond("GET", "/orders", Response{Err: ErrUnexpectedRequest}, Response{})
	transport.Respond("GET", "/account?key=private", Response{})
	request, err := http.NewRequestWithContext(t.Context(), "GET", "https://example.test/orders", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.RoundTrip(request); err != ErrUnexpectedRequest {
		t.Fatal("expected scripted error")
	}
	var unused assertionRecorder
	transport.AssertDone(&unused)
	if fmt.Sprint(unused.messages) != "[httpclienttest: unused replies: 2, including GET /account]" {
		t.Fatalf("unexpected diagnostics %v", unused.messages)
	}
	for _, path := range []string{"/orders", "/account?key=private"} {
		request, err := http.NewRequestWithContext(t.Context(), "GET", "https://example.test"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := transport.RoundTrip(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
	}
	transport.AssertDone(t)
	for _, path := range []string{"/orders", "/later"} {
		request, err := http.NewRequestWithContext(t.Context(), "POST", "https://private@example.test"+path+"?key=private#private", strings.NewReader("private"))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Authorization", "private")
		if _, err := transport.RoundTrip(request); err == nil || err.Error() != "httpclienttest: unexpected request: POST "+path {
			t.Fatal("unexpected request must report only method and path")
		}
	}
	var failures assertionRecorder
	transport.AssertDone(&failures)
	if fmt.Sprint(failures.messages) != "[httpclienttest: unexpected requests: 2, first was POST /orders]" {
		t.Fatalf("unexpected diagnostics %v", failures.messages)
	}
}

// TestInvalidTargetDiagnostic keeps malformed fixture URLs out of failures.
func TestInvalidTargetDiagnostic(t *testing.T) {
	var transport Transport
	transport.Respond("GET", "/%xx?private", Response{})
	var failure assertionRecorder
	transport.AssertDone(&failure)
	if fmt.Sprint(failure.messages) != "[httpclienttest: unused replies: 1, including GET (invalid URL)]" {
		t.Fatalf("unexpected diagnostic %v", failure.messages)
	}
}
