# Contributing

## Scope

Keep this service focused on generating specific, actionable recommendations for one supplied content or visibility gap.

Do not add:

- gap analysis or upstream evidence aggregation,
- long-form content drafting,
- recommendation priority, scores, categories, or effort estimates,
- cross-request deduplication,
- calls to other internal services,
- persistence, queues, or caches.

## API contract

Responses must remain list-shaped:

```json
{
  "recommendations": [
    { "recommendation": "..." }
  ]
}
```

Each item has exactly one field: `recommendation`.

Optional request fields (`existing_content_summary`, `max_recommendations`, `language`) must remain pointer/nil-able through DTO and domain layers so omitted values are not forwarded to provider prompts.

## Security

Never log, persist, or return `api_key`. Treat `gap_description` as sensitive; redact it as `[REDACTED_GAP_DESCRIPTION]` in provider debug request payloads.

## Development checks

Run before submitting changes:

```bash
go mod tidy
make fmt
make test
make lint
make swagger
```

Swagger annotations must match the actual request and response DTOs.

