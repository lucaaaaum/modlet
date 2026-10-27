# Roadmap

## Moderation

### Worker

- [ ] Restructure and rewrite the moderation worker.

### Reliability

- [ ] Verdict summaries within the 500 characters a `Review` accepts, so a longer answer doesn't fail the job and pay for the LLM call again on every retry.
- [ ] Permanent errors (inactive provider, rejected API key, unknown model) end the job instead of being retried.
- [ ] `failed` status for reports whose job ran out of retries, so they don't stay `pending` forever.
- [ ] Way to reprocess a failed report.
- [ ] Enqueue the moderation job in the same transaction as its report, so a crash between the commit and the enqueue can't lose it.

### Security

- [ ] Mitigate prompt injection: delimit the report's payload and treat it as data in the system prompt.

### Auditing

- [ ] Record the token usage of each moderation.
- [ ] Record MCP tool calls (`MCPTool`, `MCPToolCall`).

## Reports

### Registration

- [ ] Reference MCP servers by name in `POST /reports`, as profiles and providers already are, with the server's `name` made immutable so a rename can't break clients that reference it.

### Lifecycle

- [ ] Endpoints to resolve and cancel a report.
- [ ] Set a report's `severity` and `category`.
- [ ] `GET /reports` with filters.

### Notifications

- [ ] Webhook that notifies the client when a report's review is ready, instead of polling.

## AI

### Providers

- [ ] Provider API keys encrypted at rest.

## Access

- [ ] Authentication.

## Platform

### Database

- [x] Timestamps returned in UTC, guaranteed by the API itself, with nothing for the user to configure.
- [x] Versioned migrations instead of `Schema.Create`.

### Server

- [ ] Graceful shutdown of the HTTP server and the River client.
- [ ] Port read from the configuration.

### Tests

- [x] Unit tests: effort mapping, `ParseModelRef`, request validations.
- [ ] Integration test of the moderation worker against a fake LLM, once the worker is rewritten.
