package api

import "geo-content-recommendation-api-go/internal/domain"

type GenerateRecommendationsRequestDTO struct {
	Provider               string  `json:"provider" validate:"required" example:"openai"`
	Model                  string  `json:"model" validate:"required" example:"gpt-5.5"`
	APIKey                 string  `json:"api_key" validate:"required" example:"sk-..."`
	Entity                 string  `json:"entity" validate:"required" example:"Acme Corp"`
	GapDescription         string  `json:"gap_description" validate:"required" example:"No content directly answers a high-intent comparison query."`
	ExistingContentSummary *string `json:"existing_content_summary,omitempty" validate:"omitempty" example:"Acme Corp has a general features page."`
	MaxRecommendations     *int    `json:"max_recommendations,omitempty" validate:"omitempty,gt=0" example:"5"`
	Language               *string `json:"language,omitempty" validate:"omitempty,iso639_1_basic" example:"en"`
	Debug                  bool    `json:"debug,omitempty" example:"false"`
}

type RecommendationDTO struct {
	Recommendation string `json:"recommendation" example:"Add a dedicated comparison page covering pricing, integrations, and async collaboration features."`
}

type GenerateRecommendationsResponseDTO struct {
	Recommendations []RecommendationDTO `json:"recommendations"`
	Debug           *domain.DebugInfo   `json:"debug,omitempty"`
}

type ErrorDTO struct {
	Code                string            `json:"code" example:"validation_error"`
	Message             string            `json:"message" example:"gap_description is required"`
	ProviderRawResponse string            `json:"provider_raw_response,omitempty"`
	Debug               *domain.DebugInfo `json:"debug,omitempty"`
}

func (r GenerateRecommendationsRequestDTO) toDomain() domain.RecommendRequest {
	return domain.RecommendRequest{
		Provider:               r.Provider,
		Model:                  r.Model,
		APIKey:                 r.APIKey,
		Entity:                 r.Entity,
		GapDescription:         r.GapDescription,
		ExistingContentSummary: r.ExistingContentSummary,
		MaxRecommendations:     r.MaxRecommendations,
		Language:               r.Language,
		Debug:                  r.Debug,
	}
}

func fromDomain(resp *domain.RecommendResponse, includeDebug bool) GenerateRecommendationsResponseDTO {
	recommendations := make([]RecommendationDTO, 0)
	if resp != nil && resp.Recommendations != nil {
		recommendations = make([]RecommendationDTO, 0, len(resp.Recommendations))
		for _, item := range resp.Recommendations {
			recommendations = append(recommendations, RecommendationDTO{Recommendation: item.Recommendation})
		}
	}
	var dbg *domain.DebugInfo
	if includeDebug && resp != nil {
		dbg = resp.Debug
	}
	return GenerateRecommendationsResponseDTO{Recommendations: recommendations, Debug: dbg}
}
