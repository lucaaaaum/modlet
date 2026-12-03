# AGENTS.md

This file provides guidance to coding agents working with code in this repository.

## What this is

`modlet` (from the Middle English suffix *-let*, "a small moderator") is a Go API that performs AI-driven content moderation on arbitrary platforms via HTTPS. Clients submit a `Report` payload, which is queued as a background job, run through an LLM agent (optionally backed by MCP tool servers) via the `charm.land/fantasy` agent framework, and turned into a `Review` with a moderation verdict (`positive` / `negative` / `inconclusive`).

## Build, run, and dev commands

This project uses Nix flakes for reproducible dependencies. Vendored Go modules are committed under `vendor/`.

```sh
# Preferred build (uses nix + flakes)
nix build .#api

# Regular Go build/run, recommended while iterating
go build ./...
go run ./cmd/api

# direnv (loads the dev shell, which sources the gitignored .env)
direnv allow
```

The Nix code lives under `nix/`, as in the Buraco do Mago projects: `nix/packages/api` builds the API (`buildGo127Module`, matching the `go` directive in `go.mod`; nixpkgs' default `go` lags behind it), and `nix/modules/api.nix` is the NixOS module exposed as `nixosModules.api` (`services.modlet.api`), which runs the API as a systemd service and loads its secrets (`DATABASE_URL`) from `secretsFile`. The flake itself only wires those and the dev shells: `default`, `cuda` and `rocm` differ only in the Ollama build, and all of them bring Go, ent, PostgreSQL and the golang-migrate CLI (built with the `postgres` and `sqlite3` drivers), and source the gitignored `.env` for local secrets.

Environment variables (see `internal/infrastructure/config/config.go`):
- `DATABASE_URL` — Postgres connection string (default `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`)
- `OPENAI_API_KEY` — optional; at boot, creates a provider named `openai` with this key if none exists yet (it never overwrites one, so keys rotated through `PATCH /ai/providers/{id}` stick). Every other provider is registered through the API.

Tests use the standard library only (table-driven, no assertion library) and live next to the code they cover, in `<file>_test.go`, so unexported functions such as `effortOptions` or `validateProviderAccess` are tested directly. Run them with `go test ./...` (or `go test ./path/to/pkg -run TestName` for a single test). Tests that need PostgreSQL, such as the `ModerationWorker` ones, start a throwaway server from `TestMain` with the dev shell's `initdb` and `pg_ctl` (in a temporary directory, on a free port) and give each test its own migrated database; outside the dev shell, without `initdb` on PATH, they are skipped. They swap the LLM for a fake `moderation.Moderator`.

### Changing the schema

After changing anything under `ent/schema/`, regenerate ent and write the migration for the change:

```sh
go generate ./ent
go mod tidy && go mod vendor     # always: generation leaves the ent CLI's deps in go.sum
go run ./cmd/migrations <name>   # e.g. add_report_notes
```

Migrations are versioned SQL files under `internal/infrastructure/database/migrations/`, embedded in the binary and applied by the API at boot (golang-migrate, under an advisory lock). `cmd/migrations` diffs the ent schema against what the existing files describe, by replaying them with Atlas on a throwaway database it creates on the `DATABASE_URL` server, and writes a new `<timestamp>_<name>.up.sql` plus `atlas.sum`. The schema only rolls forward: there are no down migrations, so undo a change with a new migration. Never edit a committed migration (`atlas.sum` makes the next generation fail if one changes), and review the generated SQL before committing it. When a change needs existing data handled (renaming a column, which Atlas plans as a drop and an add, or a new required column on a table with rows), edit the new, uncommitted file by hand, rewrite `atlas.sum` with `go run ./cmd/migrations -hash`, and check that `go run ./cmd/migrations <name>` then reports that the migrations already match the ent schema.

A migration that fails midway leaves golang-migrate's `schema_migrations` row marked dirty, and the API refuses to boot until it is cleared: undo or finish the failed statements by hand, then record the last fully applied version with `migrate -path internal/infrastructure/database/migrations -database "$DATABASE_URL" force <version>` from the dev shell.

Removing a schema doesn't remove its generated code: delete `ent/<entity>/` and `ent/<entity>*.go` by hand before regenerating. Nor does the generated migration drop tables, including the join table of a removed many-to-many edge: add the `DROP TABLE` to it by hand, as above.

### API documentation

The OpenAPI spec is generated at runtime by [Huma v2](https://huma.rocks) from the operation types: there is no generation step. While the API runs, the spec is served at `/openapi.json` (and `.yaml`) and the Scalar reference UI at `/docs`. Document the API through struct tags (`doc:`, `enum:`, `minLength:`, `default:`, …) and the `Summary` / `Description` set in each `MapEndpoints`.

## Conventions

- **This is a Domain-Driven Design codebase, and the domain knows nothing of persistence**: ent depends on the domain to map it into tables, never the other way. See *Domain model* below.
- **Comments**: avoid them as much as possible; the default is no comment at all. When one is truly necessary, it always explains *why* (a non-obvious constraint, a workaround, a tradeoff), never *how* or *what* the code does: if the code needs that, it isn't clear enough, and adding a comment instead of fixing the design is treated as sloppy design. Exported Go doc comments are the one other case, and they too state what the API promises and why, not how it is implemented. Follow the usual good practices: keep comments short, keep them true when the code changes, and never leave commented-out code, TODOs, or notes about the change history.
- **Naming**: write `Id`, never `ID`, in the identifiers we write (`ReportId`, `GetReportById`, `profileId`). Only the code ent generates keeps `ID` (`ProfileID`, `review.ByID`).
- **Function/method ordering**: within a file, define functions and methods sequentially in depth-first order — i.e. a function is followed immediately by the functions it calls (each of those followed by what *they* call, recursively), before moving on to the next sibling. Don't group by kind (e.g. all handlers, then all helpers) or alphabetically.

## Architecture

### Domain model

- **Domain**: `internal/domain` holds types, rules and contracts with no notion of storage or wire formats: it never imports ent, and its structs carry no `json` or other encoding tags.
- **Entities**: the ent entities are the persistence model, used as they are by the application, the handlers and the workers. Read them from the generated structs, and change them only through ent builders (`client.Report.UpdateOneID(id).SetStatus(…).Save(ctx)`), so validators, defaults and hooks always run.
- **Value objects**: field types with real behavior, or whose values the domain needs, are Go types in `internal/domain` bound to the field through `GoType` (`ai.Effort`, `ai.ProviderKind`, `moderation.Verdict`). Field-level rules that only concern storage (normalization, formatting) live in ent validators and hooks.
- **Invariants**: rules that span several fields or entities and must hold for every write are ent hooks or CHECK constraints.
- **Application services**: use-case rules (validations, multi-step workflows) are plain functions on ent entities. Add a repository only where it encapsulates real access logic, never as a generic CRUD wrapper over what ent already generates. Queries must apply the same normalization as writes, because hooks run only on mutations.
- **Crossing into the domain**: the domain never receives an entity. Its callers convert entities into domain structs at the boundary, as `ModerationWorker` builds a `moderation.ModerationRequest` from the report and its configuration.
- **Domain contracts**: `internal/domain` holds the interfaces the domain depends on (`moderation.Moderator`) and pure domain rules (`ai.ParseModelRef`); `internal/infrastructure` holds their concrete adapters. Third-party SDK types (fantasy, MCP, River) never cross into the domain or the application.
- **API layer (Huma)**: never return or accept ent structs. Each entity has one DTO plus one constructor from the entity (`moderation.ReportDto` / `moderation.FromEntity(*ent.Report)`), reused by every endpoint, and each operation has its own input struct, because create and update accept different fields.

### Layering

The code follows a light domain/application/infrastructure split under `internal/`, with `ent` as the ORM/persistence layer and `cmd/api` as the HTTP + worker entrypoint:

- **`internal/domain/moderation`** — core domain type: the `Moderator` interface (`Moderate(ctx, ModerationRequest) (*ModerationResponse, ModerationTrace, error)`), whose errors wrap `ErrPermanent` when retrying the same request would fail the same way. The `ModerationTrace` (the tools each MCP server listed, and the calls the agent made) comes back even with an error, so calls made before a failure are still recorded. This is the seam between "something moderates a report" and any specific LLM backend. A `ModerationRequest` carries the payload and a `ModerationConfiguration`: the `Provider` account, the model, the effort, an optional system prompt, the step limit and the `MCPServer`s. The configuration's optional `ExtraReviewSchema` asks for extra fields, which the response returns in `Extra` next to the summaries and the `Verdict`.
- **`internal/domain/ai`** — `ProviderKind`, `Effort` (`none` … `max`) and `ModelRef` (`ParseModelRef("provider/model")`, split on the first slash). ent uses the two enums through `GoType`, so they are the single source of their values. `OutputSchema` describes a structured output in the subset of JSON Schema every provider accepts (all properties required, at most 5 levels and 100 properties): `Validate` checks a schema, `ValidateValue` checks a model's answer against it.
- **`internal/infrastructure/fantasy`** — the concrete `Moderator` implementation (`FantasyModerator`) built on `charm.land/fantasy`. `main.go` creates one `FantasyModerator` and injects it into the worker; each `Moderate` builds the fantasy provider for the request's provider kind (`provider.go`: `openai`, `anthropic`, `google`, `openrouter`, and `openai_compat` / `ollama` through the OpenAI-compatible provider; `ollama`'s base URL is the server root and defaults to `http://localhost:11434`). `effortOptions` maps the domain effort to each provider's options, approximating levels a provider lacks to the closest one (e.g. Anthropic has no `none`/`minimal`, so they become `low`; Google tops out at `HIGH`). Moderating connects to each configured MCP server over `mcp.StreamableClientTransport`, exposes their tools to the agent as `fantasy.AgentTool`s (see `mcp_tool.go`), recording each server's listing and every tool call in a `traceRecorder` (`trace.go`), runs the agent loop (capped at the configuration's step limit), closes the MCP sessions when done, then makes a second structured-output call (`model.GenerateObject`) to get the final `report_summary` / `review_summary` / `status` verdict. When the configuration has an `extra_review_schema`, the call also asks for an `extra` object shaped by it (`toFantasySchema` marks every property required), and the answer is checked with `OutputSchema.ValidateValue` before it becomes the review's `extra`. `classify` wraps in `moderation.ErrPermanent` every `fantasy.ProviderError` that fantasy itself deems not retryable (a rejected API key, an unknown model, a bad request; rate limits, 5xx and transport errors stay transient), as it does a provider that cannot be built.
- **`internal/application/{ai,moderation}`** — DTOs and entity→DTO mapping (e.g. `moderation.FromEntity`) used by HTTP handlers, decoupling the wire format from `ent` generated types. DTO fields carry Huma `doc:` (and `enum:` for ent enums) tags, since they define the OpenAPI contract.
- **`internal/application/uow`** — the unit of work (`uow.Manager`). See *Unit of work* below.
- **`internal/infrastructure/config`** — env-based config loading.
- **`internal/infrastructure/database`** — `Open` (the `*sql.DB`, with the session time zone pinned to UTC) and `Migrate` (the embedded migrations). See *Changing the schema* above.
- **`cmd/migrations`** — the migration generator.
- **`ent/schema`** — source of truth for the data model; everything else under `ent/` is generated — never hand-edit generated files, change the schema and regenerate. See *Ent conventions* below.
- **`cmd/api/handlers`** — Huma operations, one file per resource (`reports.go`, `reviews.go`, `mcp.go`, `providers.go`, `profiles.go`). Each handler exposes `MapEndpoints(huma.API)`, which opens a `huma.NewGroup` tagged with the resource name and registers its operations through the route helpers in `routes.go`; `pagination.go` holds `PageRequest` / `PageBody[T]` / `PageResponse[T]` (`limit`/`offset`, `total_count`/`items`). Each operation has its own input struct (path/query params plus a `Body`), and each resource has one response type (`ReportResponse{Body *moderation.ReportDto}`) reused by its endpoints.
- **`cmd/api/workers`** — River queue workers. `ModerationWorker` loads the `Report` with its `ReportConfiguration`, and the configuration's `Provider` and active `MCPServer`s, in a read transaction (rejecting inactive providers), converts them into a `moderation.ModerationRequest`, runs the injected `Moderator` outside any transaction, then persists the resulting `Review` and a `succeeded` `ReportAttempt`, and marks the `Report` `reviewed`, in a single write transaction. A failure wrapping `moderation.ErrPermanent`, from the moderator or from the worker itself (an inactive provider, a report without configuration), cancels the job with `river.JobCancel` instead of letting River retry it; any other error is retried. Every attempt syncs the `MCPTool`s from the trace and records its `MCPToolCall`s with it; every failed attempt records a `failed` `ReportAttempt` with the error, on a context of its own so a job timeout doesn't prevent it; failing to record it is only logged. The worker is idempotent: River may retry a job whose write already committed (its own completion runs on a separate pgx pool, so it is not atomic with ours), so a report that is no longer `pending` ends the job successfully without a new review. The report is updated with a `status = pending` predicate *before* the review is inserted, so its row lock serializes concurrent runs of the same job. `ModerationSweepWorker` runs every minute as a River periodic job, in its own `sweep` queue so moderation can't starve it, and with a single attempt since the next sweep comes sooner than a retry: it lists every `moderation` job River still keeps as `cancelled` or `discarded` whose report is still `pending` (an `EXISTS` on `reports` in the `JobList` query, so reports already failed never come back) and that has no other `moderation` job still unfinalized (a reprocessed report, whose old job no longer speaks for it), however long ago it ended, and marks those reports `failed`. It records nothing else: the failed attempts already tell why, and an attempt cut short by a crash leaves no row, which is accepted. A sweep is needed because River's rescuer discards a job whose process crashed on its last attempt without any worker, hook or event seeing it.
- **`cmd/api/main.go`** — wires everything: the database connection and its migrations, the ent client on top of it, the `uow.Manager`, River client + migrations + worker registration (and the periodic moderation sweep), an insert-only River client on the same `*sql.DB` for enqueueing, a `net/http` mux served on `:8080` with the Huma API on top (`humago` adapter, Scalar docs, request logging middleware via `charm.land/log`), a plain `GET /ping`, and the route groups (`/reports`, `/reviews`, `/ai/mcp`, `/ai/providers`, `/ai/profiles`), and the seeding of the `openai` provider from `OPENAI_API_KEY`.

### Unit of work

Every HTTP operation and every worker step runs in exactly one database transaction, opened and closed by `uow.Manager`. Nothing else begins, commits or rolls back a transaction.

- Routes are registered through the helpers in `cmd/api/handlers/routes.go` (`get`, `post`, `patch`, taking optional `func(*huma.Operation)` modifiers), never with `huma.Get` / `huma.Post` directly. `newReadWriteRouters(group, manager)` returns a `read` and a `write` router; choosing one declares whether the operation writes. `Manager.Read` uses a read-only transaction, which PostgreSQL enforces. Creating operations set `o.DefaultStatus = http.StatusCreated`.
- An operation is `func(context.Context, *Input) (*Output, error)`. Huma binds and validates `Input` (path, query, body) before the wrapper runs; the wrapper then runs the operation in the transaction and commits before Huma writes the response, so a failed commit never reaches the client as a success.
- Errors map to HTTP in `toStatusError`: a `huma.StatusError` (e.g. `huma.Error404NotFound(...)`) passes through, ent not-found → 404, ent validation errors → 422, unique-constraint violations → 409, other constraint errors (such as a missing referenced row) → 422, anything else → logged and 500.
- The unit of work opens the `*sql.Tx` itself and binds an ent client to it (with a driver that makes ent's own multi-statement transactions join it). Handlers and workers get that client with `uow.Client(ctx)`, and hold no `*ent.Client` of their own.
- Writes outside ent that must commit with the unit of work take its transaction from `uow.Transaction(ctx)`. River jobs are enqueued this way, through an insert-only River client on the `database/sql` driver (`riverdatabasesql`), so a report and its job commit together; the working River client keeps its own pgx pool.
- Never keep a transaction open across slow external calls (LLM requests, MCP calls): split the work into separate `Read` / `Write` units around them, as `ModerationWorker` does.

### Ent conventions

- Every entity embeds `BaseMixin` (`ent/schema/mixin.go`): a UUIDv7 `id` plus `created_at` / `updated_at`, always in UTC. Do not declare these fields by hand.
- Schemas with hooks or runtime defaults make ent register them in the generated `modlet/ent/runtime` package, so every program or test that creates an `ent.Client` imports it blank (`_ "modlet/ent/runtime"`); without it, creating any entity panics on a nil default.
- String fields are declared through `varchar(field.String("name"), n)` (`ent/schema/varchar.go`), never with a bare `MaxLen`: it sets both the Go validator and the `varchar(n)` column, which ent would otherwise leave unbounded on PostgreSQL.
- A field that holds a domain struct is a `jsonb` column with a `ValueScanner` that converts through an unexported mirror struct carrying the `json` tags, since domain structs have none (`outputSchema(field.Bytes("extra_review_schema"))`, `ent/schema/outputschema.go`). ent calls the type's `Validate()` on every write that sets the field, so only set it when there is a value: setting a nil pointer calls `Validate` on nil.
- Enums whose values the domain also needs are declared in `internal/domain` with a `Values()` method and used through `field.Enum(...).GoType(...)`, never duplicated with `Values(...)`.
- FK columns are named after their edge, `<edge>_id` (`report_id`, `provider_id`, `profile_id`), declared as edge fields (`field.UUID("provider_id", uuid.UUID{})` plus `.Field("provider_id")` on the edge) instead of the names ent derives (`report_configuration_provider`). The edge is usually named after the entity, and after its role when the table references that entity more than once, or itself (`parent_id`). Renaming an existing FK column needs a hand-edited migration (see *Changing the schema*), since the generated one drops the column with its data.
- Every FK sets its `OnDelete` explicitly with `entsql.OnDelete`: `Cascade` for rows meaningless without their parent (a report's reviews and configuration, a server's tools, a tool's calls), `Restrict` for references that must not disappear under history (the `Provider` behind report configurations and profiles, the `Profile` behind reports — deactivate them instead), `SetNull` for optional references. Many-to-many join tables always cascade.
- Don't flip an edge's direction (`edge.To` ↔ `edge.From`) on an existing relation: ent derives the FK column name from it, so the column would be renamed and existing data orphaned.
- A many-to-many needs the inverse `edge.From(...).Ref(...)` on the other entity: without it ent makes the edge one-to-many, with an FK on the target that lets each target row belong to a single owner.

### Data model (`ent/schema`)

- `Report` — has a JSON `payload`, a `status` lifecycle (`pending` → `reviewed`/`canceled`, or `failed` when River gave up on its moderation job; `reviewed` and `failed` reports go back to `pending` when reprocessed), an optional immutable edge to the `Profile` it was registered with, the `ReportConfiguration` it is moderated with, one-or-more `Review`s, and the `ReportAttempt`s of its moderation.
- `ReportConfiguration` — how a report is moderated: the profile's setup with the registration's overrides applied, copied rather than referenced so it stays true whatever is registered later. It has a required edge to its `Provider`, the `model` (the provider's own identifier), an optional `effort`, a `system_prompt`, `max_steps` (1–50, default 10), an optional `extra_review_schema` and the `MCPServer`s the agent may consult (many-to-many), all immutable, and belongs to exactly one `Report` (unique `report_id`).
- `Review` — the verdict for a report: summaries plus `status` (`inconclusive`/`positive`/`negative`, a `moderation.Verdict`) and, when the configuration has an `extra_review_schema`, the `extra` fields shaped by it, tied immutably to the `Report` and to the `ReportAttempt` that produced it (unique, so an attempt produces at most one review). It has no model of its own: the report's setup is immutable, so all its reviews share it.
- `ReportAttempt` — one run of a report's moderation job that ran to the end: a `status` (`succeeded` or `failed`), the `error` of a failed one (truncated by a hook to the 2000 bytes of its `varchar` at a rune boundary; a CHECK keeps it present exactly when the attempt failed), and explicit `started_at` / `finished_at`, immutable and tied to the `Report` (cascading). It is written only when the run ends, so a run cut short by a crash leaves none. Attempts stay as history once a later one reviews the report.
- `Provider` — one account on an LLM API: a unique, immutable `name` (lowercase, no slash, since it prefixes model references), an immutable `kind`, an optional `base_url`, a sensitive `api_key` (write-only in the API, which only reports `has_api_key`), and an `active`/`inactive` `status`. `openai_compat` needs a `base_url`; every kind but `openai_compat` and `ollama` needs an `api_key`.
- `Profile` — a named moderation setup: provider, `model`, `effort`, `system_prompt`, `max_steps` (1–50, default 10), an optional `extra_review_schema` and MCP servers (many-to-many, like a report configuration's). Everything but `description` and `status` is immutable, so a profile keeps describing the reports that used it; create a new one to change it.
- `MCPServer` / `MCPTool` / `MCPToolCall` — registered MCP tool servers; the tools they expose (names unique per server), with their `description` (truncated by a hook to 2000 bytes), `input_schema` and an `available`/`unavailable` `status`, synced by the worker from each listing it gets (an upsert, so concurrent jobs don't collide; tools a server stops listing become `unavailable`, never deleted); and the calls the agent made, each tied to its `ReportAttempt` (cascading) and its `MCPTool` (`Restrict`, so a call never loses its tool), with the `arguments`, a `succeeded`/`failed` `status`, the `result` (truncated to 10000 bytes) and `started_at` / `finished_at`.

### Request flow

1. `POST /reports` (`handlers.ReportHandler.RegisterReport`) takes an optional `profile` Id and an optional `configuration` (`model` as `"provider/model"`, `effort`, `system_prompt`, `max_steps`, `mcp_servers`, `extra_review_schema`), and needs at least a profile or a configuration model. It starts from the active profile's setup and replaces each field the configuration gives (an `mcp_servers` list replaces the profile's, so `[]` leaves none, and an `extra_review_schema` replaces the profile's schema), checks that the resulting provider is active, saves the `Report` and its `ReportConfiguration`, and enqueues a `workers.ModerationArgs{ReportId}` River job in the same transaction.
2. `ModerationWorker.Work` picks up the job, loads the report's configuration and its provider, builds the `FantasyModerator`, and calls `Moderate` with the configuration and the raw JSON payload.
3. The moderator runs the agent (with MCP tools attached), then extracts a structured verdict and returns it.
4. The worker persists a `Review` and flips the `Report` to `reviewed`.
5. `GET /reports/:id` and `GET /reviews`/`GET /reviews/:id` (reports with their `configuration`, with its provider and MCP servers, eager-loaded) `GET /reports/:id/attempts` (paginated, newest first) and `GET /reports/:id/attempts/:attemptId` (with its MCP tool calls) expose the results.
6. `POST /reports/:id/reprocess` (`ReprocessReport`) puts a `reviewed` or `failed` report back to `pending` with the same configuration and enqueues a new job in the same transaction (`pending` and `canceled` reports get a 409); the new run adds its attempts and, when it succeeds, a new review, keeping the earlier ones.
