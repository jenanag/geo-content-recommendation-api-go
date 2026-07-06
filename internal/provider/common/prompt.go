package common

import (
	"fmt"
	"strings"

	"geo-content-recommendation-api-go/internal/domain"
)

const (
	ResponseSchemaName = "content_recommendation_response"
	RedactedInput      = "[REDACTED_GAP_DESCRIPTION]"
)

func SystemInstructions() string {
	return strings.Join([]string{
		"You are a structured-output service that generates specific, actionable content recommendations for closing one identified AEO/GEO content or visibility gap.",
		"Do not perform gap analysis, draft finished content, rank recommendations, score recommendations, or call other services.",
		"Ground every recommendation in the supplied gap description and entity, not generic content advice.",
		"Return only JSON matching the provided schema with no text outside the JSON response.",
	}, " ")
}

func BuildUserInput(req domain.RecommendRequest) string {
	return buildUserInput(req, false)
}

func BuildRedactedUserInput(req domain.RecommendRequest) string {
	return buildUserInput(req, true)
}

func buildUserInput(req domain.RecommendRequest, redacted bool) string {
	var b strings.Builder
	b.WriteString("Entity: ")
	b.WriteString(req.Entity)
	b.WriteByte('\n')
	b.WriteString("Gap description: ")
	if redacted {
		b.WriteString(RedactedInput)
	} else {
		b.WriteString(req.GapDescription)
	}
	b.WriteByte('\n')
	if req.ExistingContentSummary != nil {
		b.WriteString("Existing content summary: ")
		b.WriteString(*req.ExistingContentSummary)
		b.WriteByte('\n')
	}
	if req.MaxRecommendations != nil {
		fmt.Fprintf(&b, "Maximum recommendations: %d\n", *req.MaxRecommendations)
	}
	if req.Language != nil {
		b.WriteString("Language: ")
		b.WriteString(*req.Language)
		b.WriteByte('\n')
	}
	b.WriteString("\nInstructions:\n")
	b.WriteString("Generate recommendations specific enough that a writer could act on them directly. ")
	b.WriteString("If existing content is supplied, extend or improve it rather than duplicating it. ")
	b.WriteString("If a maximum is supplied, treat it as a soft cap. ")
	b.WriteString("If the gap is too vague to support concrete suggestions, return an empty recommendations array. ")
	b.WriteString("Each recommendation must be a single actionable prose suggestion in the recommendation field.")
	return b.String()
}

func ResponseSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"recommendations"},
		"properties": map[string]any{
			"recommendations": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"recommendation"},
					"properties": map[string]any{
						"recommendation": map[string]any{"type": "string"},
					},
				},
			},
		},
	}
}
