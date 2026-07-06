package openai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestOpenAIProviderRecommendBasicAndCapped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer key" {
			t.Fatalf("unexpected auth header: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(openAIResponse(`{"recommendations":[{"recommendation":"one"},{"recommendation":"two"},{"recommendation":"three"}]}`)))
	}))
	defer server.Close()

	max := 2
	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	resp, err := provider.Recommend(context.Background(), domain.RecommendRequest{
		APIKey:             "key",
		Model:              "gpt-5.5",
		Entity:             "Acme",
		GapDescription:     "gap",
		MaxRecommendations: &max,
	})
	if err != nil {
		t.Fatalf("Recommend returned error: %v", err)
	}
	if len(resp.Recommendations) != 2 || resp.Recommendations[0].Recommendation != "one" {
		t.Fatalf("unexpected recommendations: %#v", resp.Recommendations)
	}
	if resp.Debug == nil || resp.Debug.ProviderRawResponse == "" || resp.Debug.ProviderRequestPayload == "" {
		t.Fatalf("expected debug fields to be populated: %#v", resp.Debug)
	}
}

func TestOpenAIProviderMalformedProviderResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(openAIResponse(`{"recommendations":[{"value":"wrong"}]}`)))
	}))
	defer server.Close()

	provider := NewOpenAIProviderWithBaseURL(server.Client(), server.URL)
	_, err := provider.Recommend(context.Background(), domain.RecommendRequest{APIKey: "key", Model: "gpt-5.5", Entity: "Acme", GapDescription: "gap"})
	if err == nil || domain.ErrorCode(err) != domain.CodeMalformedProviderResponse {
		t.Fatalf("expected malformed provider response, got %v", err)
	}
}

func openAIResponse(outputText string) string {
	contentText, _ := json.Marshal(outputText)
	return strings.ReplaceAll(`{
		"id":"resp_test",
		"object":"response",
		"created_at":0,
		"status":"completed",
		"model":"gpt-5.5",
		"output":[{"id":"msg_test","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":__TEXT__,"annotations":[]}]}]
	}`, "__TEXT__", string(contentText))
}
