package api

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestHealthReadyLiveHandlers(t *testing.T) {
	h := NewHandler(&stubUseCase{}, mustValidator(t), slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), 32768, true)
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"live", h.Live, `"ok"`},
		{"ready", h.Ready, `"ready"`},
		{"health", h.Health, `"healthy"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rr := httptest.NewRecorder()
			tc.handler(rr, httptest.NewRequest(http.MethodGet, "/", nil))
			if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), tc.want) {
				t.Fatalf("unexpected response %d %s", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestReadyNotReady(t *testing.T) {
	h := NewHandler(&stubUseCase{}, mustValidator(t), slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), 32768, false)
	rr := httptest.NewRecorder()
	h.Ready(rr, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if rr.Code != http.StatusServiceUnavailable || !strings.Contains(rr.Body.String(), domain.CodeInternalError) {
		t.Fatalf("unexpected response %d %s", rr.Code, rr.Body.String())
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := RequestIDFromContext(r.Context()); got != "abc" {
			t.Fatalf("unexpected request id: %q", got)
		}
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Request-ID", "abc")
	rr := httptest.NewRecorder()
	RequestIDMiddleware(next).ServeHTTP(rr, r)
	if got := rr.Header().Get("X-Request-ID"); got != "abc" {
		t.Fatalf("unexpected response request id: %q", got)
	}
}

func TestRequestIDMiddlewareGeneratesID(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := RequestIDFromContext(r.Context()); got == "" {
			t.Fatalf("expected generated request id")
		}
	})
	rr := httptest.NewRecorder()
	RequestIDMiddleware(next).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rr.Header().Get("X-Request-ID"); got == "" {
		t.Fatalf("expected generated response request id")
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil))
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("boom") })
	rr := httptest.NewRecorder()
	RecoveryMiddleware(logger)(panicHandler).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusInternalServerError || !strings.Contains(rr.Body.String(), domain.CodeInternalError) {
		t.Fatalf("unexpected response %d %s", rr.Code, rr.Body.String())
	}
}

func TestNewRouterRoutes(t *testing.T) {
	svc := &stubUseCase{resp: &domain.RecommendResponse{Recommendations: []domain.Recommendation{}}}
	router := NewRouter(NewHandler(svc, mustValidator(t), slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), 32768, true), slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)))
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate-recommendations", strings.NewReader(`{"provider":"openai","model":"gpt-5.5","api_key":"key","entity":"Acme","gap_description":"gap"}`))
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected route to return 200, got %d %s", rr.Code, rr.Body.String())
	}
}

func TestRequestIDFromContextEmpty(t *testing.T) {
	if got := RequestIDFromContext(context.Background()); got != "" {
		t.Fatalf("expected empty request id, got %q", got)
	}
}

func mustValidator(t *testing.T) *RequestValidator {
	t.Helper()
	v, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}
	return v
}
