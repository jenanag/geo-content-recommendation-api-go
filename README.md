# GEO Content Recommendation API

Stateless internal microservice for generating specific, actionable content recommendations to close an identified AEO/GEO visibility gap.

This service runs after upstream content gap analysis and before downstream content drafting. It converts one supplied gap description into concrete prose suggestions. It does not discover gaps, draft content, rank recommendations, call internal services, or deduplicate recommendations across calls.

## API

- `POST /api/v1/generate-recommendations`
- `GET /live` → `{"status":"ok"}`
- `GET /ready` → `{"status":"ready"}` when configured and wired
- `GET /health` → `{"status":"healthy"}`
- `GET /swagger/index.html`

Example request:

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

Response:

```json
{
  "recommendations": [
    { "recommendation": "Add a dedicated comparison page contrasting Acme Corp with top remote-team-focused competitors on pricing, integrations, and async collaboration features." }
  ]
}
```

`existing_content_summary`, `max_recommendations`, and `language` are optional and only forwarded to the provider prompt when supplied.

## Architecture

- `cmd/server`: wiring, HTTP server, dependency injection.
- `internal/api`: HTTP handlers, validation, JSON serialization, Swagger annotations.
- `internal/service`: use case and provider invocation timeout.
- `internal/provider`: provider factory.
- `internal/provider/common`: shared prompt, strict schema, parsing, redacted debug payload, and raw response capture helpers.
- `internal/provider/openai`: OpenAI transport/auth adapter using the official SDK and Responses API.
- `internal/domain`: models, interfaces, typed errors.
- `internal/config`: environment configuration.

## Security and redaction

`api_key` is request-scoped only and is never logged, cached, persisted, or returned. `gap_description` is treated as sensitive text and redacted from provider debug request payloads as `[REDACTED_GAP_DESCRIPTION]`.

## Run locally

```bash
go mod download
go run ./cmd/server
```

## Test, lint, build

```bash
make fmt
make test
make lint
make build
```

## Swagger

```bash
make swagger
```

Swagger UI is available at `/swagger/index.html` when the server runs.

## Docker

```bash
docker compose up --build
```

## Adding a provider

Add a new adapter under `internal/provider/{name}` that implements `domain.Recommender`, then add it to `Factory.NewRecommender`. Reuse `internal/provider/common` for shared prompt/schema/parser/raw-capture behavior where possible. Keep transport and auth adapter-specific.
