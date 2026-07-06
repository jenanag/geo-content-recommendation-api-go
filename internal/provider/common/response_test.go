package common

import "testing"

func TestParseProviderResponseTruncatesMaxRecommendations(t *testing.T) {
	max := 2
	got, err := ParseProviderResponse(`{"recommendations":[{"recommendation":"one"},{"recommendation":"two"},{"recommendation":"three"}]}`, &max)
	if err != nil {
		t.Fatalf("ParseProviderResponse returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 recommendations, got %d", len(got))
	}
	if got[1].Recommendation != "two" {
		t.Fatalf("unexpected truncation result: %#v", got)
	}
}

func TestParseProviderResponseAllowsEmptyRecommendations(t *testing.T) {
	got, err := ParseProviderResponse(`{"recommendations":[]}`, nil)
	if err != nil {
		t.Fatalf("ParseProviderResponse returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty valid result, got %#v", got)
	}
}

func TestParseProviderResponseRejectsUnknownFields(t *testing.T) {
	if _, err := ParseProviderResponse(`{"recommendations":[{"recommendation":"one","priority":1}]}`, nil); err == nil {
		t.Fatalf("expected unknown item field to be rejected")
	}
	if _, err := ParseProviderResponse(`{"recommendations":[],"confidence":0.9}`, nil); err == nil {
		t.Fatalf("expected unknown top-level field to be rejected")
	}
}
