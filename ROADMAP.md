# Roadmap

## Moderation

### Worker

- [x] Restructure and rewrite the moderation worker.

### Reviews

- [x] No dedicated summaries: a review holds only the verdict, and a client that wants `report_summary` / `review_summary` asks for them as extra fields, so a client that doesn't use them doesn't pay for them.

### Prompts

- [x] Default system prompt configurable in the application, instead of a constant in the moderator: through the configuration file, the environment or `PATCH /system/settings`, along with the prompt injection guard, as in lum.

### Reliability

- [x] Verdict summaries within the 500 characters a `Review` accepts, so a longer answer doesn't fail the job and pay for the LLM call again on every retry.
- [x] Permanent errors (inactive provider, rejected API key, unknown model) end the job instead of being retried.
- [x] `failed` status for reports whose job ran out of retries, so they don't stay `pending` forever.
- [x] Sweep interval read from the configuration, instead of the fixed minute of the periodic job that fails reports whose moderation River gave up on.
- [x] Indexes for the sweep query: `reports.status` and the `report_id` in the moderation jobs' args.
- [x] Way to reprocess a report: a failed one, or a reviewed one whose MCP tools may now answer differently (`POST /reports/{id}/reprocess`).
- [x] Enqueue the moderation job in the same transaction as its report, so a crash between the commit and the enqueue can't lose it.

### Security

- [x] Mitigate prompt injection: delimit the report's payload and treat it as data in the system prompt.

### Auditing

- [x] Record the token usage of each moderation.
- [x] Record MCP tool calls (`MCPTool`, `MCPToolCall`).

## Reports

### Registration

- [x] Reference MCP servers by ID or by name in `POST /reports`, with the server's `name` made immutable so a rename can't break clients that reference it.

### Lifecycle

- [x] Endpoint to cancel a report.
- [x] `GET /reports` with filters.
- [x] Deleting reports: specific ones, a range of Ids (UUIDv7, so ordered by creation), or every report older than a date, to keep only the last 30 or 7 days, or to delete all of last year.
- [x] Retention of reports, set by an administrator: delete reports older than a week, a month or a year, or after a configurable period, or never; with a period per verdict, so positive reports can be kept longer than negative or inconclusive ones.

### Notifications

- [x] Webhooks that tell clients when a report is reviewed or fails, instead of polling: chosen per profile and per report, signed following Standard Webhooks, and retried by River.
- [x] Every event can be sent through webhooks (attempts, tool calls, reprocessing, …), each webhook choosing the ones it receives, so a client could, say, monitor modlet live from a dashboard.
- [x] An entity recording each webhook delivery and its attempts, for logging and auditing.

## AI

### Providers

- [x] Provider API keys encrypted at rest.

## Access

- [x] Authentication with API tokens (`Authorization: Bearer`), stored as SHA-256 hashes, expiring after a number of days or never, and revoked for good.
- [x] Permission groups for tokens, made of `resource:read` and `resource:write` permissions: built-in ones (`administrator`, `moderation`, `read`, `maintenance`) and custom ones made through the API. Every token belongs to one, and no token can hand out a permission it lacks.
- [x] Record when each token was last used, gathered in memory and written once a minute by each instance, so requests don't turn every read into a write.

## Platform

### Database

- [x] Timestamps returned in UTC, guaranteed by the API itself, with nothing for the user to configure.
- [x] Versioned migrations instead of `Schema.Create`.

### Configuration

- [x] Every environment variable prefixed with `MODLET_` (`MODLET_DATABASE_URL`, `MODLET_PORT`, …), as lum does with `LUM_`, so modlet's settings can't collide with other programs' in the same environment.
- [x] A TOML configuration file, as in lum: `modlet.toml` found in the working directory, `~/.config/modlet/` or `/etc/modlet/`, or wherever `MODLET_CONFIG_FILE` points, with every key optional and each `MODLET_` variable overriding the key it matches, plus a commented `modlet.example.toml` showing the defaults.

### Server

- [x] Validation errors returned without ent's `ent: validator failed for field …` prefix, which leaks an internal detail.
- [x] Graceful shutdown of the HTTP server and the River client.
- [x] Port read from the configuration.
- [x] Rename the binary from `api` to `modlet` (`cmd/api` → `cmd/modlet`), since it is the only one shipped and now has subcommands (`modlet token create`).
- [x] The application knows the version it runs (set at build time) and reports it as the MCP client's version, instead of a hardcoded `1.0.0`.

### Tests

- [x] Unit tests: effort mapping, `ParseModelRef`, request validations.
- [x] Integration test of the moderation worker, against PostgreSQL and a fake moderator.
- [x] Integration test of the `FantasyModerator` against a fake LLM server, covering the agent loop and the structured verdict.
- [x] 90% coverage of the hand-written code, required by CI on every pull request and again before a release.

## Cleanup

Mechanics from earlier ideas that nothing uses or changes. Decide whether each one stays (and gets used) or goes:

- [x] Remove `severity` and `ReportCategory` from reports: each platform asks for its own severity and categories through an extra review schema.
- [x] Remove the `resolved` status and `resolved_at`: modlet only moderates, and what a platform does with the verdict is its own business.
- [x] `MCPTool` and `MCPToolCall`, which nothing wrote: they now record the tools each server lists and the calls of each attempt (see *Auditing*).
- [x] Reports with one or more `Review`s: they stay, since reprocessing a reviewed report adds a review.
- [x] Remove the `openai` provider seeded from `OPENAI_API_KEY`: every provider is registered through the API.
