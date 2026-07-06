package common

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCaptureResponseBody(t *testing.T) {
	resp := &http.Response{Body: io.NopCloser(strings.NewReader("raw body"))}
	var raw string
	got, err := CaptureResponseBody(resp, &raw)
	if err != nil {
		t.Fatalf("CaptureResponseBody returned error: %v", err)
	}
	if got != resp || raw != "raw body" {
		t.Fatalf("unexpected capture: raw=%q got=%v", raw, got)
	}
	body, _ := io.ReadAll(got.Body)
	if string(body) != "raw body" {
		t.Fatalf("response body was not restored: %q", string(body))
	}
}

func TestCaptureResponseBodyNilInputs(t *testing.T) {
	var raw string
	if got, err := CaptureResponseBody(nil, &raw); err != nil || got != nil {
		t.Fatalf("nil response should pass through")
	}
	resp := &http.Response{}
	if got, err := CaptureResponseBody(resp, &raw); err != nil || got != resp {
		t.Fatalf("nil body should pass through")
	}
}
