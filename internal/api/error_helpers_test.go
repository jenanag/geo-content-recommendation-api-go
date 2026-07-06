package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestDefaultMessage(t *testing.T) {
	cases := map[string]string{
		domain.CodeValidationError:           "validation failed",
		domain.CodeInvalidProvider:           "unsupported provider",
		domain.CodeProviderUnavailable:       "provider unavailable",
		domain.CodeProviderTimeout:           "provider request timed out",
		domain.CodeMalformedProviderResponse: "provider response could not be parsed",
		"other":                              "internal server error",
	}
	for code, want := range cases {
		if got := defaultMessage(code); got != want {
			t.Fatalf("defaultMessage(%s)=%q, want %q", code, got, want)
		}
	}
}

func TestDebugInfoForErrorFallbacks(t *testing.T) {
	if got := debugInfoForError(errors.New("plain")); got != nil {
		t.Fatalf("expected nil debug for plain error, got %#v", got)
	}
	appErr := &domain.AppError{ProviderRawResponse: "raw-only"}
	got := debugInfoForError(appErr)
	if got == nil || got.ProviderRawResponse != "raw-only" {
		t.Fatalf("expected raw-only debug info, got %#v", got)
	}
}

func TestRawProviderResponseForError(t *testing.T) {
	err := &domain.AppError{ProviderRawResponse: "raw"}
	if got := rawProviderResponseForError("anthropic", domain.CodeMalformedProviderResponse, err); got != "" {
		t.Fatalf("non-openai provider should not expose raw response, got %q", got)
	}
	if got := rawProviderResponseForError("openai", domain.CodeProviderTimeout, err); got != "" {
		t.Fatalf("timeout should not expose raw response, got %q", got)
	}
	if got := rawProviderResponseForError("openai", domain.CodeProviderUnavailable, err); got != "raw" {
		t.Fatalf("expected raw response, got %q", got)
	}
}

func TestWriteAppErrorDefaults(t *testing.T) {
	rr := httptest.NewRecorder()
	writeAppError(rr, "openai", domain.NewError(domain.CodeInvalidProvider, "", nil), false)
	if rr.Code != http.StatusBadRequest || rr.Body.String() == "" {
		t.Fatalf("unexpected response %d %s", rr.Code, rr.Body.String())
	}
}
