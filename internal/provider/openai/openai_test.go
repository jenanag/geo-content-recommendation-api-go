package openai

import (
	"encoding/json"
	"strings"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
	"geo-content-recommendation-api-go/internal/provider/common"
)

func TestProviderRequestPayloadRedactsGapDescriptionAndExcludesAPIKey(t *testing.T) {
	req := domain.RecommendRequest{
		Provider:       "openai",
		Model:          "gpt-5.5",
		APIKey:         "secret-key",
		Entity:         "Acme Corp",
		GapDescription: "sensitive gap description",
	}

	payload := providerRequestPayload(req)

	if strings.Contains(payload, "secret-key") || strings.Contains(payload, "api_key") {
		t.Fatalf("provider request payload leaked api key: %s", payload)
	}
	if strings.Contains(payload, "sensitive gap description") {
		t.Fatalf("provider request payload leaked gap description: %s", payload)
	}
	if !strings.Contains(payload, common.RedactedInput) {
		t.Fatalf("provider request payload missing redacted placeholder: %s", payload)
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
}
