# modlet

From the middle english suffix *-let*, a *modlet* is a small moderator. Because of its nature, it can perform moderation on any platform - given the platform can make HTTPS calls.

Did I forget saying it's packed with agentic AI functionality?

## How it works

A platform submits a report (any JSON payload) to `POST /reports`. modlet queues it, hands it to an LLM agent that may consult the MCP servers you registered, and stores the agent's verdict as a review: `positive`, `negative` or `inconclusive`, with whatever extra fields the platform asked for, such as a summary of the report and of the review.

Reports are moderated with a **profile** (a named setup: model, effort, system prompt, step limit and MCP servers, and optionally extra review fields), with a configuration given inline (the same fields, the model as `provider/model`), or with a profile plus inline overrides of any of its fields. Providers are accounts on an LLM API: OpenAI, Anthropic, Google, OpenRouter, Ollama or any OpenAI-compatible server.

## Building it

*Just use nix*:

```sh
nix build .#modlet
```

If you badly want to use another build system, the regular `go build ./cmd/modlet` works too, as long as you have Go 1.27.

## Running it

modlet needs a PostgreSQL database. It creates and migrates its schema by itself at boot.

Settings come from a `modlet.toml` (in the working directory, `~/.config/modlet/` or `/etc/modlet/`, or wherever `MODLET_CONFIG_FILE` points) and from `MODLET_` environment variables, which override the file's keys. `modlet.example.toml` lists every key with its default.

| Variable                 | Description                                                                                                                                      |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| `MODLET_DATABASE_URL`           | PostgreSQL connection string. Defaults to `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`.                                    |
| `MODLET_ENCRYPTION_KEY` | Required. 32 random bytes in base64 (`openssl rand -base64 32`) that encrypt the providers' API keys in the database. Keep it: if it changes, set each provider's `api_key` again. |
| `MODLET_PORT`                   | Port the API listens on. Defaults to `8080`.                                                                                                     |
| `MODLET_DEFAULT_SYSTEM_PROMPT`  | The system prompt of reports whose registration and profile give none. Defaults to a built-in moderation prompt. |
| `MODLET_PROMPT_INJECTION_GUARD` | `true` or `false`. Whether reports get the prompt injection guard when neither their registration nor their profile chooses. Defaults to `true`. |
| `MODLET_JOB_GRACE_PERIOD`       | How long running moderations get to finish when the API stops, as a Go duration such as `60s` or `2m`. Defaults to `60s`.                        |
| `MODLET_SWEEP_INTERVAL`         | How often reports whose moderation was given up on are marked `failed`, as a Go duration such as `30s` or `5m`. Defaults to `1m`.                |
| `MODLET_RETENTION_POSITIVE_DAYS`, `MODLET_RETENTION_NEGATIVE_DAYS`, `MODLET_RETENTION_INCONCLUSIVE_DAYS`, `MODLET_RETENTION_UNREVIEWED_DAYS` | How many days reports are kept before they are deleted, by the verdict of their latest review, or for `failed` and `canceled` reports, from 0 to 3650. Defaults to `0`, which keeps them forever. |

The default system prompt, the prompt injection guard and the retention periods can also change while modlet runs, through `PATCH /system/settings`, unless the file or the environment sets them.

### On NixOS

The flake exposes a NixOS module that runs the API as a systemd service:

```nix
{
  inputs.modlet.url = "github:lucaaaaum/modlet";

  outputs = { nixpkgs, modlet, ... }: {
    nixosConfigurations.host = nixpkgs.lib.nixosSystem {
      modules = [
        modlet.nixosModules.modlet
        {
          services.modlet = {
            enable = true;
            secretsFile = "/run/secrets/modlet";
          };
        }
      ];
    };
  };
}
```

The module's `port`, `promptInjectionGuard`, `jobGracePeriod` and `sweepInterval` options set the matching `MODLET_` variables, and `settings` writes any other key to the `modlet.toml` the service reads. `secretsFile` is an environment file holding `MODLET_DATABASE_URL` and `MODLET_ENCRYPTION_KEY`. systemd loads it when the service starts, so it never passes through the Nix store, and it works with secret managers such as sops-nix.

## Using it

While the API runs, its reference lives at `/docs`, and the OpenAPI spec at `/openapi.json` (or `/openapi.yaml`).

| Resource        | What it holds                                     |
| --------------- | ------------------------------------------------- |
| `/ai/providers` | LLM API accounts and their keys                   |
| `/ai/profiles`  | Named moderation setups                           |
| `/ai/mcp`       | MCP servers the agent may consult                 |
| `/reports`      | Reports to moderate                               |
| `/reviews`      | The verdicts                                      |
| `/webhooks`     | Endpoints told about reports' events, per report or global, and their deliveries |
| `/tokens`       | API tokens                                        |
| `/groups`       | What each token may do                            |

### Authenticating

Every request but `/ping`, `/docs` and the OpenAPI spec needs an API token, sent as `Authorization: Bearer <token>`. The first one is issued by the `modlet` binary itself, against the same database as the API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

It prints the token once: store it, since modlet keeps only its hash. It belongs to the `administrator` group, which may do everything (`-group` picks another). On NixOS, the module puts `modlet` on the system's `PATH`, and the database URL is the one in your `secretsFile`. Further tokens are issued and revoked through `/tokens`, each in a permission group: the built-in `administrator`, `moderation`, `read` and `maintenance`, or one of your own, made through `/groups` from permissions such as `reports:write` or `reviews:read`. A token never hands out a permission it lacks, and its `last_used_at` tells when it was last used.

### Extra review fields

Every review carries the verdict, and only what else the platform asks for: a summary of the report and of the review, a severity from its own scale, a category or the words that broke a rule. It describes those fields in an `extra_review_schema`, on a profile or in a report's `configuration`, and the review returns them in `extra`:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "review_summary": { "type": "string", "description": "Why you reached the verdict, in one or two sentences" },
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

The schema is a subset of JSON Schema: `type` (`object`, `array`, `string`, `number`, `integer`, `boolean`), `description`, `properties`, `items`, `enum`, `minimum` / `maximum` and `minLength` / `maxLength`, nested at most 5 levels deep and with at most 100 properties in all. **Every property is required**: the model always fills them all, since some providers refuse optional fields, so there is no `required` keyword. When a field may not apply, say in its `description` what the model should return then, such as an empty string or list.

## Contributing

We use nix flakes to provide dependencies across developers. The dev shell brings Go, ent, PostgreSQL, the golang-migrate CLI and Ollama. Use `nix develop .#cuda` or `nix develop .#rocm` for an Ollama with GPU acceleration.

Settings for local runs, such as `MODLET_DATABASE_URL`, go in a `.env` file at the repository root, which the dev shell loads, or in a `modlet.toml`; both are gitignored.

### Branches and releases

modlet follows [Git Flow](https://www.atlassian.com/git/tutorials/comparing-workflows/gitflow-workflow), without a `develop` branch:

1. Work for the next version gathers in a `release/vX.Y.Z` branch, created from `main`, through regular pull requests.
2. Urgent fixes go in a `hotfix/vX.Y.Z` branch, also created from `main`, numbered after the last release.
3. `main` only takes release and hotfix branches of a version greater than the last release, and every merge into it publishes that version: the pipeline tags it and attaches the binaries to a GitHub release. A release into `main` also publishes the [wiki](https://github.com/lucaaaaum/modlet/wiki) from `docs/en` and updates the [website](https://modlet.lucasrenato.com).
4. From 1.0 on, a major version that still needs fixes after the next one comes out gets a `support/vN` branch, cut from the parent of its latest release's tag (`git push origin v1.4.2^:refs/heads/support/v1`). It only takes `hotfix/vN.Y.Z` branches, created from it, of a version greater than the major's last release, and publishes them like `main`, without marking them as the latest release. A fix both lines need goes in two hotfixes, one into each. Versions before 1.0 have no support branches.

Every pull request is built with Nix and tested before it can be merged.

### Keeping the documentation up to date

The user documentation lives in [`docs/`](docs/), one folder per language: `en` (the source), `pt`, `es`, `fr`, `zh`, `hi`, `ar`, `bn`, `ru` and `ur`. It is published to the documentation site and, in English, to the GitHub wiki.

**The documentation is always up to date.** A pull request that changes anything a user can see (an endpoint, a field, a default, a limit, an error, a setting, how something behaves) changes the pages that describe it in the same pull request, in English and in every translation. A pull request that leaves the documentation describing something modlet no longer does is not finished.

- Each language has the same files, with the same names. A new page goes into every folder.
- Translate the prose, including the human text in examples, such as summaries and messages. Keep in English what is part of the API or of a command: JSON keys, enum values (`positive`, `scam`, …), endpoints, headers, event names, environment variables and code.
- Pages link to each other with relative paths (`reports.md#lifecycle`). A link to a section uses that section's heading in the same language, so check the anchors when you change a heading.

### Using direnv

We **highly** recommend using [direnv](https://direnv.net/) to load the dev shell automatically. You can install it with your package manager of choice, and then enable it in the project root:

```sh
echo "use flake" > .envrc
direnv allow
```

### Building the project

Regular Go builds work just fine and are recommended while developing:

```sh
go build ./...
go run ./cmd/modlet
```

### Updating entities

Entities are defined in `ent/schema`. After changing them, regenerate the ent code and write the migration for the change:

```sh
go generate ./ent
go mod tidy && go mod vendor
go run ./cmd/migrations <name>
```

The last command compares the schema with the existing migrations and writes the next one to `internal/infrastructure/database/migrations`. It needs the PostgreSQL server in `MODLET_DATABASE_URL`, where it creates and drops a throwaway database. Migrations only roll forward: to undo a change, write a new one.
