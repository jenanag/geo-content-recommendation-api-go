package service

import (
	"context"
	"time"

	"geo-content-recommendation-api-go/internal/domain"
)

type ProviderFactory interface {
	NewRecommender(provider string) (domain.Recommender, error)
}

type ContentRecommendationService struct {
	factory     ProviderFactory
	callTimeout time.Duration
}

func NewContentRecommendationService(factory ProviderFactory, callTimeout time.Duration) *ContentRecommendationService {
	return &ContentRecommendationService{factory: factory, callTimeout: callTimeout}
}

func (s *ContentRecommendationService) GenerateRecommendations(ctx context.Context, req domain.RecommendRequest) (*domain.RecommendResponse, error) {
	provider, err := s.factory.NewRecommender(req.Provider)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()

	resp, err := provider.Recommend(callCtx, req)
	if err != nil {
		if callCtx.Err() == context.DeadlineExceeded && domain.ErrorCode(err) != domain.CodeProviderTimeout {
			return nil, domain.NewError(domain.CodeProviderTimeout, "provider call timed out", context.DeadlineExceeded)
		}
		return nil, err
	}
	return resp, nil
}
