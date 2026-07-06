# Architecture

Stateless internal microservice for generating specific, actionable content recommendations to close an identified AEO/GEO visibility gap.

## Pipeline role

`geo-content-recommendation-api-go` is a single GEO pipeline stage:

```text
content gap analysis -> geo-content-recommendation-api-go -> content drafting
```

The service consumes one caller-supplied gap description and returns a plain list of prose recommendation objects. It intentionally does not analyze upstream evidence, decide priority, generate final copy, deduplicate across calls, persist state, or call other internal services.

## Dependency graph

`cmd/server` wires dependencies into `internal/api`, which calls `internal/service`, which calls the domain provider interface implemented by adapter packages under `internal/provider/{name}`. Provider adapters reuse `internal/provider/common` for prompt, schema, parsing, redacted debug payload, and raw response body capture behavior.

```text
cmd/server -> api -> service -> domain.Recommender <- provider/openai
                                      ^                    |
                                      |                    v
                                  provider/common <- provider factory
config ----^
```

## Request lifecycle

1. API receives `POST /api/v1/generate-recommendations`.
2. Body size is capped by `MAX_REQUEST_BODY_BYTES` before JSON parsing.
3. JSON is decoded strictly and validated.
4. Optional fields stay nil when omitted and are not forwarded into the provider prompt.
5. The handler passes the incoming request context to the service; it does not create provider timeouts itself.
6. Service selects a provider through the factory and wraps exactly one provider call with `PROVIDER_CALL_TIMEOUT`.
7. OpenAI provider builds a structured-output Responses API request using shared `provider/common` prompt and schema helpers.
8. Provider common parsing validates structured JSON strictly, allows an empty `recommendations` array, and truncates to `max_recommendations` after parse when supplied.
9. API serializes `recommendations` as single-field objects: `{ "recommendation": "..." }`.

## Security/redaction

Provider API keys are request-scoped only. Never log or persist API keys. Never log sensitive gap descriptions. Debug provider request payloads redact the gap description as `[REDACTED_GAP_DESCRIPTION]` and exclude `api_key` entirely.

## Statelessness

There is no persistence, cache, mutable global state, retry state, in-memory cross-request state, or internal service fan-out. Each request is handled independently.
