package provider

import (
	"testing"

	"geo-content-recommendation-api-go/internal/domain"
)

func TestNewRecommenderOpenAI(t *testing.T) {
	factory := NewFactory(nil)
	recommender, err := factory.NewRecommender(" OpenAI ")
	if err != nil {
		t.Fatalf("NewRecommender returned error: %v", err)
	}
	if recommender == nil {
		t.Fatalf("expected recommender")
	}
}

func TestNewRecommenderInvalidProvider(t *testing.T) {
	factory := NewFactory(nil)
	_, err := factory.NewRecommender("bad")
	if err == nil || domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected invalid provider error, got %v", err)
	}
}
