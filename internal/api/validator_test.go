package api

import (
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestValidatorRequiresFieldsAndTrimmedGapDescription(t *testing.T) {
	v, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}

	fields := v.Validate(GenerateRecommendationsRequestDTO{
		Provider:       "openai",
		Model:          "gpt-5.5",
		APIKey:         "key",
		Entity:         "Acme",
		GapDescription: "   ",
	})

	if !hasField(fields, "gap_description") {
		t.Fatalf("expected gap_description validation error, got %#v", fields)
	}
}

func TestValidatorOptionalFields(t *testing.T) {
	v, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}
	empty := " "
	zero := 0
	badLang := "eng"

	fields := v.Validate(GenerateRecommendationsRequestDTO{
		Provider:               "openai",
		Model:                  "gpt-5.5",
		APIKey:                 "key",
		Entity:                 "Acme",
		GapDescription:         "gap",
		ExistingContentSummary: &empty,
		MaxRecommendations:     &zero,
		Language:               &badLang,
	})

	for _, field := range []string{"existing_content_summary", "max_recommendations", "language"} {
		if !hasField(fields, field) {
			t.Fatalf("expected %s validation error, got %#v", field, fields)
		}
	}
}

func TestValidatorAllowsNilOptionalFields(t *testing.T) {
	v, err := NewRequestValidator()
	if err != nil {
		t.Fatal(err)
	}
	fields := v.Validate(GenerateRecommendationsRequestDTO{
		Provider:       "openai",
		Model:          "gpt-5.5",
		APIKey:         "key",
		Entity:         "Acme",
		GapDescription: "gap",
	})
	if len(fields) != 0 {
		t.Fatalf("expected no validation errors, got %#v", fields)
	}
}

func hasField(fields []domain.FieldError, want string) bool {
	for _, field := range fields {
		if field.Field == want {
			return true
		}
	}
	return false
}
