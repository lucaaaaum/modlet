# modlet

From the middle english suffix *-let*, a *modlet* is a small moderator. Because of its nature, it can perform moderation on any platform - given the platform can make HTTPS calls.

Did I forget saying it's packed with agentic AI functionality?

## How it works

A platform submits a report (any JSON payload) to `POST /reports`. modlet queues it, hands it to an LLM agent that may consult the MCP servers you registered, and stores the agent's verdict as a review: `positive`, `negative` or `inconclusive`, with a summary of the report and of the review.

Reports are moderated with a **profile** (a named setup: model, effort, system prompt, step limit and MCP servers), with a configuration given inline (the same fields, the model as `provider/model`), or with a profile plus inline overrides of any of its fields. Providers are accounts on an LLM API: OpenAI, Anthropic, Google, OpenRouter, Ollama or any OpenAI-compatible server.

## Building it

*Just use nix*:

```sh
nix build .#api
```

If you badly want to use another build system, the regular `go build ./cmd/api` works too, as long as you have Go 1.27.

## Running it

modlet needs a PostgreSQL database. It creates and migrates its schema by itself at boot.

| Variable         | Description                                                                                                                             |
| ---------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`   | PostgreSQL connection string. Defaults to `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`.                           |
| `OPENAI_API_KEY` | Optional. Registers an `openai` provider with this key at boot, if none exists yet. Every other provider is registered through the API. |

The API listens on port `8080`.

### On NixOS

The flake exposes a NixOS module that runs the API as a systemd service:

```nix
{
  inputs.modlet.url = "github:lucaaaaum/modlet";

  outputs = { nixpkgs, modlet, ... }: {
    nixosConfigurations.host = nixpkgs.lib.nixosSystem {
      modules = [
        modlet.nixosModules.api
        {
          services.modlet.api = {
            enable = true;
            secretsFile = "/run/secrets/modlet";
          };
        }
      ];
    };
  };
}
```

`secretsFile` is an environment file holding `DATABASE_URL`. systemd loads it when the service starts, so it never passes through the Nix store, and it works with secret managers such as sops-nix.

## Using it

While the API runs, its reference lives at `/docs`, and the OpenAPI spec at `/openapi.json` (or `/openapi.yaml`).

| Resource        | What it holds                     |
| --------------- | --------------------------------- |
| `/ai/providers` | LLM API accounts and their keys   |
| `/ai/profiles`  | Named moderation setups           |
| `/ai/mcp`       | MCP servers the agent may consult |
| `/reports`      | Reports to moderate               |
| `/reviews`      | The verdicts                      |

## Contributing

We use nix flakes to provide dependencies across developers. The dev shell brings Go, ent, PostgreSQL, the golang-migrate CLI and Ollama. Use `nix develop .#cuda` or `nix develop .#rocm` for an Ollama with GPU acceleration.

Secrets for local runs, such as `OPENAI_API_KEY`, go in a `.env` file at the repository root. It is gitignored, and the dev shell loads it.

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
go run ./cmd/api
```

### Updating entities

Entities are defined in `ent/schema`. After changing them, regenerate the ent code and write the migration for the change:

```sh
go generate ./ent
go mod tidy && go mod vendor
go run ./cmd/migrations <name>
```

The last command compares the schema with the existing migrations and writes the next one to `internal/infrastructure/database/migrations`. It needs the PostgreSQL server in `DATABASE_URL`, where it creates and drops a throwaway database. Migrations only roll forward: to undo a change, write a new one.
