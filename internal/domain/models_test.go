package domain

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestAppErrorHelpers(t *testing.T) {
	base := errors.New("boom")
	appErr := NewError(CodeInvalidProvider, "unsupported provider", base)
	if !strings.Contains(appErr.Error(), CodeInvalidProvider) || !errors.Is(appErr.Unwrap(), base) {
		t.Fatalf("unexpected app error behavior: %v", appErr)
	}

	debug := &DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 7}
	debugErr := NewProviderDebugError(CodeMalformedProviderResponse, "bad", base, debug)
	if ProviderRawResponse(debugErr) != "raw" {
		t.Fatalf("expected raw provider response")
	}
	gotDebug := ProviderDebugInfo(debugErr)
	if gotDebug == nil || gotDebug.ProviderRequestPayload != "payload" || gotDebug.DurationMS != 7 {
		t.Fatalf("unexpected debug info: %#v", gotDebug)
	}
}

func TestErrorCodeAndHTTPStatus(t *testing.T) {
	cases := []struct {
		code   string
		status int
	}{
		{CodeValidationError, http.StatusBadRequest},
		{CodeInvalidProvider, http.StatusBadRequest},
		{CodeProviderUnavailable, http.StatusBadGateway},
		{CodeMalformedProviderResponse, http.StatusBadGateway},
		{CodeProviderTimeout, http.StatusGatewayTimeout},
		{CodeInternalError, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		if got := HTTPStatusForCode(tc.code); got != tc.status {
			t.Fatalf("HTTPStatusForCode(%s)=%d, want %d", tc.code, got, tc.status)
		}
	}
	if got := ErrorCode(NewError(CodeInvalidProvider, "bad", nil)); got != CodeInvalidProvider {
		t.Fatalf("unexpected app error code: %s", got)
	}
	if got := ErrorCode(context.DeadlineExceeded); got != CodeProviderTimeout {
		t.Fatalf("unexpected deadline code: %s", got)
	}
	if got := ErrorCode(errors.New("x")); got != CodeInternalError {
		t.Fatalf("unexpected fallback code: %s", got)
	}
}

func TestProviderDebugInfoFallbacks(t *testing.T) {
	if ProviderRawResponse(errors.New("x")) != "" || ProviderDebugInfo(errors.New("x")) != nil {
		t.Fatalf("non-app errors should not expose provider metadata")
	}
	appErr := &AppError{Metadata: ProviderMetadata{RawResponse: "raw", Duration: 2 * time.Millisecond}}
	if ProviderRawResponse(appErr) != "raw" {
		t.Fatalf("expected metadata raw response")
	}
	if got := ProviderDebugInfo(appErr); got == nil || got.DurationMS != 2 {
		t.Fatalf("unexpected metadata debug info: %#v", got)
	}
}
