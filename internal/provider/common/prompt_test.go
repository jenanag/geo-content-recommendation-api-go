package common

import (
	"strings"
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestBuildUserInputOptionalFieldsOmittedWhenNil(t *testing.T) {
	req := domain.RecommendRequest{
		Entity:         "Acme Corp",
		GapDescription: "No remote team comparison content.",
	}

	got := BuildUserInput(req)

	for _, absent := range []string{"Existing content summary:", "Maximum recommendations:", "Language:"} {
		if strings.Contains(got, absent) {
			t.Fatalf("expected %q to be omitted from prompt: %s", absent, got)
		}
	}
	if !strings.Contains(got, "Entity: Acme Corp") || !strings.Contains(got, "Gap description: No remote team comparison content.") {
		t.Fatalf("prompt missing required fields: %s", got)
	}
}

func TestBuildUserInputIncludesProvidedOptionalFields(t *testing.T) {
	summary := "Acme has a general features page."
	max := 3
	lang := "en"
	req := domain.RecommendRequest{
		Entity:                 "Acme Corp",
		GapDescription:         "No comparison page.",
		ExistingContentSummary: &summary,
		MaxRecommendations:     &max,
		Language:               &lang,
	}

	got := BuildUserInput(req)

	for _, want := range []string{"Existing content summary: Acme has a general features page.", "Maximum recommendations: 3", "Language: en"} {
		if !strings.Contains(got, want) {
			t.Fatalf("prompt missing %q: %s", want, got)
		}
	}
}

func TestBuildRedactedUserInputRedactsGapDescription(t *testing.T) {
	req := domain.RecommendRequest{Entity: "Acme", GapDescription: "sensitive gap"}
	got := BuildRedactedUserInput(req)
	if strings.Contains(got, "sensitive gap") {
		t.Fatalf("redacted prompt leaked gap description: %s", got)
	}
	if !strings.Contains(got, RedactedInput) {
		t.Fatalf("redacted prompt missing placeholder: %s", got)
	}
}

func TestResponseSchemaUsesRecommendationFieldOnly(t *testing.T) {
	schema := ResponseSchema()
	props := schema["properties"].(map[string]any)
	items := props["recommendations"].(map[string]any)["items"].(map[string]any)
	itemProps := items["properties"].(map[string]any)
	if _, ok := itemProps["recommendation"]; !ok {
		t.Fatalf("schema missing recommendation field")
	}
	if _, ok := itemProps["value"]; ok {
		t.Fatalf("schema must not expose template value field")
	}
}
