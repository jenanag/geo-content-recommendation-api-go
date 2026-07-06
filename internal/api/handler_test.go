package api

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

type stubUseCase struct {
	resp *domain.RecommendResponse
	err  error
	req  domain.RecommendRequest
}

func (s *stubUseCase) GenerateRecommendations(ctx context.Context, req domain.RecommendRequest) (*domain.RecommendResponse, error) {
	s.req = req
	return s.resp, s.err
}

func TestGenerateRecommendationsSuccessDebugFalseOmitsDebug(t *testing.T) {
	svc := &stubUseCase{resp: &domain.RecommendResponse{
		Recommendations: []domain.Recommendation{{Recommendation: "Add a remote teams comparison page."}},
		Debug:           &domain.DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 1},
	}}
	rr := postGenerateRecommendations(t, svc, `{"provider":"openai","model":"gpt-5.5","api_key":"key","entity":"Acme","gap_description":"gap","debug":false}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), "debug") {
		t.Fatalf("debug=false should omit debug: %s", rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"recommendation":"Add a remote teams comparison page."`) {
		t.Fatalf("missing recommendation output: %s", rr.Body.String())
	}
}

func TestGenerateRecommendationsSuccessDebugTrueIncludesDebug(t *testing.T) {
	svc := &stubUseCase{resp: &domain.RecommendResponse{
		Recommendations: []domain.Recommendation{},
		Debug:           &domain.DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 1},
	}}
	rr := postGenerateRecommendations(t, svc, `{"provider":"openai","model":"gpt-5.5","api_key":"key","entity":"Acme","gap_description":"gap","debug":true}`)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"debug"`) || !strings.Contains(rr.Body.String(), `"recommendations":[]`) {
		t.Fatalf("expected debug and empty recommendations: %s", rr.Body.String())
	}
}

func TestGenerateRecommendationsErrorDebugPaths(t *testing.T) {
	appErr := domain.NewProviderDebugError(domain.CodeMalformedProviderResponse, "provider response could not be parsed", nil, &domain.DebugInfo{ProviderRawResponse: "raw", ProviderRequestPayload: "payload", DurationMS: 2})

	for _, tc := range []struct {
		name       string
		debug      bool
		want       string
		statusCode int
	}{
		{name: "debug true", debug: true, want: `"debug"`, statusCode: http.StatusBadGateway},
		{name: "debug false", debug: false, want: `"provider_raw_response":"raw"`, statusCode: http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &stubUseCase{err: appErr}
			body := map[string]any{"provider": "openai", "model": "gpt-5.5", "api_key": "key", "entity": "Acme", "gap_description": "gap", "debug": tc.debug}
			b, _ := json.Marshal(body)
			rr := postGenerateRecommendations(t, svc, string(b))
			if rr.Code != tc.statusCode {
				t.Fatalf("expected %d, got %d: %s", tc.statusCode, rr.Code, rr.Body.String())
			}
			if !strings.Contains(rr.Body.String(), tc.want) {
				t.Fatalf("expected %q in %s", tc.want, rr.Body.String())
			}
			if tc.debug && !strings.Contains(rr.Body.String(), `"provider_request_payload":"payload"`) {
				t.Fatalf("expected debug payload in %s", rr.Body.String())
			}
			if !tc.debug && strings.Contains(rr.Body.String(), `"debug"`) {
				t.Fatalf("did not expect debug in %s", rr.Body.String())
			}
		})
	}
}

func TestGenerateRecommendationsInvalidDebugType(t *testing.T) {
	svc := &stubUseCase{}
	rr := postGenerateRecommendations(t, svc, `{"provider":"openai","model":"gpt-5.5","api_key":"key","entity":"Acme","gap_description":"gap","debug":"yes"}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "debug must be a boolean") {
		t.Fatalf("expected debug bool validation message: %s", rr.Body.String())
	}
}

func postGenerateRecommendations(t *testing.T, svc *stubUseCase, body string) *httptest.ResponseRecorder {
	t.Helper()
	validator, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(svc, validator, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), 32768, true)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/generate-recommendations", strings.NewReader(body))
	rr := httptest.NewRecorder()
	h.GenerateRecommendations(rr, r)
	return rr
}
