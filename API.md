# API

## POST `/api/v1/generate-recommendations`

Generate specific, actionable recommendations for closing one identified content or visibility gap.

This endpoint consumes a gap description produced by an upstream analysis stage. It does not perform gap analysis, draft final content, score recommendations, or prioritize recommendations.

Request:

```json
{
  "provider": "openai",
  "model": "gpt-5.5",
  "api_key": "...",
  "entity": "Acme Corp",
  "gap_description": "No content directly answers 'best project management tools for remote teams', a query where CompetitorX is currently cited but Acme Corp is not.",
  "existing_content_summary": "Acme Corp has a general features page but no dedicated remote-teams comparison content.",
  "max_recommendations": 5,
  "language": "en",
  "debug": false
}
```

Required fields: `provider`, `model`, `api_key`, `entity`, `gap_description`.

Optional fields:

- `existing_content_summary`: non-empty string when present.
- `max_recommendations`: integer greater than zero when present; provider output is truncated after parse if it exceeds this cap.
- `language`: ISO 639-1 two-letter hint when present.
- `debug`: boolean.

Response:

```json
{
  "recommendations": [
    { "recommendation": "Add a dedicated comparison page contrasting Acme Corp with top remote-team-focused competitors on pricing, integrations, and async collaboration features." },
    { "recommendation": "Include a direct-answer summary paragraph near the top of remote-teams content stating which plan tier suits distributed teams." }
  ]
}
```

An empty list is valid:

```json
{ "recommendations": [] }
```

Debug response includes redacted provider request payload and raw provider response:

```json
{
  "recommendations": [],
  "debug": {
    "provider_raw_response": "...",
    "provider_request_payload": "{... [REDACTED_GAP_DESCRIPTION], no api_key ...}",
    "duration_ms": 842
  }
}
```

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `gap_description` is treated as sensitive input and is redacted in provider debug request payloads.

## Health

```json
GET /live   -> 200 {"status":"ok"}
GET /ready  -> 200 {"status":"ready"}
GET /health -> 200 {"status":"healthy"}
```

If not ready:

```json
{"code":"internal_error","message":"service not ready"}
```

## Errors

Provider failures use `provider_unavailable`, provider timeouts use `provider_timeout`, malformed provider JSON uses `malformed_provider_response`, unsupported provider names use `invalid_provider`, and request validation failures use `validation_error`.
