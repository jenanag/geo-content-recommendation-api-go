package api

import (
	"fmt"
	"regexp"
	"strings"

	"geo-content-recommendation-api-go/internal/domain"

	"github.com/go-playground/validator/v10"
)

var iso639Re = regexp.MustCompile(`^[a-z]{2}$`)

type RequestValidator struct {
	validator *validator.Validate
}

func NewRequestValidator() (*RequestValidator, error) {
	v := validator.New(validator.WithRequiredStructEnabled())
	if err := v.RegisterValidation("iso639_1_basic", func(fl validator.FieldLevel) bool {
		return iso639Re.MatchString(fl.Field().String())
	}); err != nil {
		return nil, err
	}
	return &RequestValidator{validator: v}, nil
}

func (rv *RequestValidator) Validate(req GenerateRecommendationsRequestDTO) []domain.FieldError {
	var fields []domain.FieldError
	if err := rv.validator.Struct(req); err != nil {
		for _, fieldErr := range err.(validator.ValidationErrors) {
			field := jsonFieldName(fieldErr.StructField())
			fields = append(fields, domain.FieldError{Field: field, Message: validationFieldMessage(field, fieldErr)})
		}
	}
	fields = append(fields, nonEmptyStringField("provider", req.Provider)...)
	fields = append(fields, nonEmptyStringField("model", req.Model)...)
	fields = append(fields, nonEmptyStringField("api_key", req.APIKey)...)
	fields = append(fields, nonEmptyStringField("entity", req.Entity)...)
	fields = append(fields, nonEmptyStringField("gap_description", req.GapDescription)...)
	if req.ExistingContentSummary != nil && strings.TrimSpace(*req.ExistingContentSummary) == "" {
		fields = append(fields, domain.FieldError{Field: "existing_content_summary", Message: "existing_content_summary must be non-empty when provided"})
	}
	if req.Language != nil && strings.TrimSpace(*req.Language) == "" {
		fields = append(fields, domain.FieldError{Field: "language", Message: "language must be non-empty when provided"})
	}
	return dedupeFieldErrors(fields)
}

func nonEmptyStringField(field, value string) []domain.FieldError {
	if strings.TrimSpace(value) == "" {
		return []domain.FieldError{{Field: field, Message: fmt.Sprintf("%s is required", field)}}
	}
	return nil
}

func dedupeFieldErrors(fields []domain.FieldError) []domain.FieldError {
	seen := make(map[string]bool, len(fields))
	out := make([]domain.FieldError, 0, len(fields))
	for _, field := range fields {
		key := field.Field + "\x00" + field.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, field)
	}
	return out
}

func jsonFieldName(structField string) string {
	switch structField {
	case "APIKey":
		return "api_key"
	case "GapDescription":
		return "gap_description"
	case "ExistingContentSummary":
		return "existing_content_summary"
	case "MaxRecommendations":
		return "max_recommendations"
	default:
		var b strings.Builder
		for i, r := range structField {
			if i > 0 && r >= 'A' && r <= 'Z' {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		}
		return strings.ToLower(b.String())
	}
}

func validationFieldMessage(field string, err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, err.Param())
	case "iso639_1_basic":
		return fmt.Sprintf("%s must be ISO 639-1", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}
