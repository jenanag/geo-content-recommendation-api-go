package service

import (
	"context"
	"testing"
	"time"

	"geo-content-recommendation-api-go/internal/domain"
)

type fakeFactory struct {
	recommender domain.Recommender
	err         error
}

func (f fakeFactory) NewRecommender(provider string) (domain.Recommender, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.recommender, nil
}

type fakeRecommender struct {
	resp *domain.RecommendResponse
	err  error
}

func (r fakeRecommender) Recommend(ctx context.Context, req domain.RecommendRequest) (*domain.RecommendResponse, error) {
	return r.resp, r.err
}

type blockingRecommender struct{}

func (r blockingRecommender) Recommend(ctx context.Context, req domain.RecommendRequest) (*domain.RecommendResponse, error) {
	<-ctx.Done()
	return nil, context.DeadlineExceeded
}

func TestGenerateRecommendationsReturnsProviderResponse(t *testing.T) {
	want := &domain.RecommendResponse{Recommendations: []domain.Recommendation{{Recommendation: "Add a comparison page."}}}
	svc := NewContentRecommendationService(fakeFactory{recommender: fakeRecommender{resp: want}}, time.Second)
	got, err := svc.GenerateRecommendations(context.Background(), domain.RecommendRequest{Provider: "openai"})
	if err != nil {
		t.Fatalf("GenerateRecommendations returned error: %v", err)
	}
	if got != want {
		t.Fatalf("expected provider response")
	}
}

func TestGenerateRecommendationsFactoryError(t *testing.T) {
	factoryErr := domain.NewError(domain.CodeInvalidProvider, "unsupported provider", nil)
	svc := NewContentRecommendationService(fakeFactory{err: factoryErr}, time.Second)
	_, err := svc.GenerateRecommendations(context.Background(), domain.RecommendRequest{Provider: "bad"})
	if err == nil || domain.ErrorCode(err) != domain.CodeInvalidProvider {
		t.Fatalf("expected invalid provider error, got %v", err)
	}
}

func TestGenerateRecommendationsProviderTimeout(t *testing.T) {
	svc := NewContentRecommendationService(fakeFactory{recommender: blockingRecommender{}}, time.Nanosecond)
	_, err := svc.GenerateRecommendations(context.Background(), domain.RecommendRequest{Provider: "openai"})
	if err == nil || domain.ErrorCode(err) != domain.CodeProviderTimeout {
		t.Fatalf("expected provider timeout, got %v", err)
	}
}

func TestGenerateRecommendationsProviderError(t *testing.T) {
	providerErr := domain.NewError(domain.CodeProviderUnavailable, "down", nil)
	svc := NewContentRecommendationService(fakeFactory{recommender: fakeRecommender{err: providerErr}}, time.Second)
	_, err := svc.GenerateRecommendations(context.Background(), domain.RecommendRequest{Provider: "openai"})
	if err == nil || domain.ErrorCode(err) != domain.CodeProviderUnavailable {
		t.Fatalf("expected provider unavailable, got %v", err)
	}
}
