# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`modlet` (from the Middle English suffix *-let*, "a small moderator") is a Go API that performs AI-driven content moderation on arbitrary platforms via HTTPS. Clients submit a `Report` payload, which is queued as a background job, run through an LLM agent (optionally backed by MCP tool servers) via the `charm.land/fantasy` agent framework, and turned into a `Review` with a moderation verdict (`positive` / `negative` / `inconclusive`).

## Build, run, and dev commands

This project uses Nix flakes for reproducible dependencies. Vendored Go modules are committed under `vendor/`.

```sh
# Preferred build (uses nix + flakes)
nix build .

# Regular Go build/run, recommended while iterating
go build ./...
go run ./cmd/api

# direnv (auto-loads env vars from the flake)
direnv allow
```

Environment variables (see `internal/infrastructure/config/config.go`):
- `DATABASE_URL` — Postgres connection string (default `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`)
- `OPENAI_API_KEY` — used when an `AIModel`'s provider is `openai` and it has no per-model key
- `OLLAMA_HOST` — used when an `AIModel`'s provider is `ollama` (default `http://localhost:11434`)

There are currently no `*_test.go` files in the repo. When adding tests, run them with the standard `go test ./...` (or `go test ./path/to/pkg -run TestName` for a single test).

### Regenerating ent code

After changing anything under `ent/schema/`:

```sh
go generate ./ent
go mod tidy && go mod vendor   # when generation pulls in new ent packages
```

### Regenerating Swagger docs

After changing handler doc comments or routes in `cmd/api`:

```sh
swag init -g cmd/api/main.go --parseInternal --output ./docs
```

## Conventions

- **This is a Domain-Driven Design codebase.** Respect the `internal/domain` / `internal/application` / `internal/infrastructure` boundaries described below — domain types must stay free of framework/ORM/HTTP concerns, application code orchestrates and maps to DTOs, infrastructure holds the concrete adapters (ent, fantasy, gin, river). Don't leak `ent` types or third-party SDK types across a layer boundary; map through DTOs instead.
- **Comments**: none, unless documenting a public API (exported Go doc comments) or, when truly necessary, explaining *why* something is done a particular way (a non-obvious constraint, a workaround, a tradeoff). Never comment *how* code works — if it needs that, the code itself isn't clear enough, and adding a comment instead of fixing the design is treated as sloppy design.
- **Function/method ordering**: within a file, define functions and methods sequentially in depth-first order — i.e. a function is followed immediately by the functions it calls (each of those followed by what *they* call, recursively), before moving on to the next sibling. Don't group by kind (e.g. all handlers, then all helpers) or alphabetically.

## Architecture

### Layering

The code follows a light domain/application/infrastructure split under `internal/`, with `ent` as the ORM/persistence layer and `cmd/api` as the HTTP + worker entrypoint:

- **`internal/domain/moderation`** — core domain type: the `Moderator` interface (`Moderate(ctx, ModerationRequest) (*ModerationResponse, error)`). This is the seam between "something moderates a report" and any specific LLM backend.
- **`internal/infrastructure/fantasy`** — the concrete `Moderator` implementation (`FantasyModerator`) built on `charm.land/fantasy`. It connects to each configured MCP server over `mcp.StreamableClientTransport`, exposes their tools to the agent as `fantasy.AgentTool`s (see `mcp_tool.go`), runs the agent loop (capped via `fantasy.StepCountIs(10)`), then makes a second structured-output call (`model.GenerateObject`) against a fixed JSON schema to get the final `report_summary` / `review_summary` / `status` verdict.
- **`internal/application/{ai,moderation}`** — DTOs and entity→DTO mapping (e.g. `moderation.FromEntity`) used by HTTP handlers, decoupling the wire format from `ent` generated types.
- **`internal/application/uow`** — the unit of work (`uow.Manager`). See *Unit of work* below.
- **`internal/infrastructure/config`** — env-based config loading.
- **`ent/schema`** — source of truth for the data model; everything else under `ent/` is generated — never hand-edit generated files, change the schema and regenerate. See *Ent conventions* below.
- **`cmd/api/handlers`** — Gin HTTP handlers, one file per resource (`reports.go`, `reviews.go`, `mcp.go`, `aimodels.go`). Each handler exposes `MapEndpoints` and registers its operations through the route helpers in `routes.go`; `pagination.go` holds `PageRequest` / `PageResponse[T]` (`limit`/`offset`, `total_count`/`items`).
- **`cmd/api/workers`** — River queue workers. `ModerationWorker` is the only one today: it loads the `Report` and `AIModel` in a read transaction, builds a `fantasy.Provider` for the model's provider (`openai` or `ollama`, both currently routed through the OpenAI-compatible `fantasyopenai` provider — `ollama` just points the base URL at the local Ollama server), runs `FantasyModerator.Moderate` outside any transaction, then persists the resulting `Review` and marks the `Report` `reviewed` in a single write transaction.
- **`cmd/api/main.go`** — wires everything: Gin engine + custom logging via `charm.land/log`, ent client / schema creation, the `uow.Manager`, River client + migrations + worker registration, route groups (`/reports`, `/reviews`, `/ai/mcp`, `/ai/models`), and the `/scalar` OpenAPI reference UI (spec served from `docs/swagger.json`).

### Unit of work

Every HTTP operation and every worker step runs in exactly one database transaction, opened and closed by `uow.Manager`. Nothing else begins, commits or rolls back a transaction.

- Routes are registered through the helpers in `cmd/api/handlers/routes.go` (`get`, `post`), never with `group.GET` / `group.POST` directly. `newReadWriteRouters(group, manager)` returns a `read` and a `write` router; choosing one declares whether the operation writes. `Manager.Read` uses a read-only transaction, which PostgreSQL enforces.
- An operation is `func(context.Context, *Input) (*Output, error)`. The wrapper binds `Input` from the path (`uri:` tags), the query (`form:` tags) and the JSON body, validates it once (`binding:` tags), runs the operation in the transaction and commits before writing the response, so a failed commit never reaches the client as a success. `uuid.UUID` path/query fields need `parser=encoding.TextUnmarshaler` in their tag.
- Errors map to HTTP in `writeError`: `notFound(...)` → 404, ent not-found → 404, ent validation/constraint errors → 400, anything else → logged and 500.
- Handlers and workers get the transaction's client with `uow.Client(ctx)`. They hold no `*ent.Client` and never call `client.Tx`.
- Side effects outside the database go through `uow.OnCommit(ctx, effect)`, which runs after the commit. River jobs are enqueued this way, because the River client uses its own pgx pool and a job inserted before the commit could reach the worker before the report is visible.
- Never keep a transaction open across slow external calls (LLM requests, MCP calls): split the work into separate `Read` / `Write` units around them, as `ModerationWorker` does.

### Ent conventions

- Every entity embeds `BaseMixin` (`ent/schema/mixin.go`): a UUIDv7 `id` plus `created_at` / `updated_at`, always in UTC. Do not declare these fields by hand.
- String fields always set `MaxLen`.
- Every FK sets its `OnDelete` explicitly with `entsql.OnDelete`: `Cascade` for rows meaningless without their parent (a report's reviews, a server's tools, a tool's calls), `Restrict` for references that must not disappear under history (the `AIModel` behind reports and reviews — deactivate it instead), `SetNull` for optional references (a report's category). Many-to-many join tables always cascade.
- Don't flip an edge's direction (`edge.To` ↔ `edge.From`) on an existing relation: ent derives the FK column name from it, so the column would be renamed and existing data orphaned.
- Entities are read from the generated structs and changed only through ent builders, so validators and defaults always run. Don't wrap ent in generic CRUD repositories.

### Data model (`ent/schema`)

- `Report` — has a JSON `payload`, a `severity`, a `status` lifecycle (`pending` → `reviewed`/`resolved`/`canceled`), a required immutable edge to the `AIModel` used to moderate it, edges to the `MCPServer`s it may consult, an optional `ReportCategory`, and one-or-more `Review`s.
- `Review` — the verdict for a report: summaries plus `status` (`inconclusive`/`positive`/`negative`), tied immutably to the `Report` and the `AIModel` that produced it.
- `AIModel` — a configured LLM backend: `provider` enum (`openai`/`anthropic`/`google`/`ollama`/`custom`), model name/tag/version, optional per-model `api_key` and `url`, `supports_mcp` flag, and an `active`/`inactive` `status` (inactive models are rejected by the moderation worker).
- `MCPServer` / `MCPTool` / `MCPToolCall` — registered MCP tool servers, the tools they expose, and a call log (`MCPToolCall` → `MCPTool`, timestamped by `created_at`).

### Request flow

1. `POST /reports` (`handlers.ReportHandler.RegisterReport`) creates a `Report` tied to an `AIModel` and an optional set of `MCPServer`s, then enqueues a `workers.ModerationArgs{ReportId, AIModelId}` River job once the transaction commits.
2. `ModerationWorker.Work` picks up the job, resolves the `AIModel`, builds the matching `fantasy.Provider`, and calls `FantasyModerator.Moderate` with the report's raw JSON payload.
3. The moderator runs the agent (with MCP tools attached), then extracts a structured verdict and returns it.
4. The worker persists a `Review` and flips the `Report` to `reviewed`.
5. `GET /reports/:id` and `GET /reviews`/`GET /reviews/:id` (with `category`/`ai_model` eager-loaded) expose the results.
