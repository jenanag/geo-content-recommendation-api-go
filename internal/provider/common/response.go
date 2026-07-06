package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"geo-content-recommendation-api-go/internal/domain"
)

type ProviderResponse struct {
	Recommendations []RecommendationPayload `json:"recommendations"`
}

type RecommendationPayload struct {
	Recommendation string `json:"recommendation"`
}

func ParseProviderResponse(body string, maxRecommendations *int) ([]domain.Recommendation, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(body))
	decoder.DisallowUnknownFields()
	var parsed ProviderResponse
	if err := decoder.Decode(&parsed); err != nil {
		return nil, err
	}
	if err := ensureEOF(decoder); err != nil {
		return nil, err
	}

	results := make([]domain.Recommendation, 0, len(parsed.Recommendations))
	for _, item := range parsed.Recommendations {
		value := strings.TrimSpace(item.Recommendation)
		if value == "" {
			continue
		}
		results = append(results, domain.Recommendation{Recommendation: value})
	}
	if maxRecommendations != nil && len(results) > *maxRecommendations {
		results = results[:*maxRecommendations]
	}
	return results, nil
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return fmt.Errorf("unexpected trailing data")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
