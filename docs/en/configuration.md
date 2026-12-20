---
title: Configuration
description: The configuration file and environment variables modlet reads, and the NixOS module.
---

modlet reads its settings from a configuration file, `modlet.toml`, and from environment variables, which override the file's keys. A value it can't use, or a key it doesn't know, stops it at boot, with the reason, instead of running with a default you didn't choose.

| Variable                 | Key | Default                                                              | Description                                                                                                                      |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL connection string. modlet migrates the schema at boot.                                                                |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | Required. 32 random bytes in base64, such as the output of `openssl rand -base64 32`, that encrypt the providers' API keys in the database. Keep it: if it changes, set each provider's `api_key` again. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | Port the API listens on, from 1 to 65535.                                                                                        |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Whether reports get the [prompt injection guard](reports.md#the-prompt-injection-guard) when neither their registration nor their profile chooses. |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | How long running moderations get to finish when modlet stops, as a Go duration such as `60s` or `2m`.                            |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | How often modlet looks for reports whose moderation was given up on and marks them `failed`, as a Go duration such as `1m`. |

## The configuration file

modlet looks for `modlet.toml` in the working directory, then in `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` and `/etc/modlet/`, and reads the first it finds; `MODLET_CONFIG_FILE` names another one instead. Every key is optional:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

The repository's `modlet.example.toml` lists every key with its default. Keep secrets such as the database URL in the environment rather than in the file.

## Stopping

On `SIGINT` or `SIGTERM`, modlet stops taking requests, finishes the open ones, and gives the moderations already running `MODLET_JOB_GRACE_PERIOD` to finish. Those still running then are cancelled and retried at the next start. A second signal stops it at once.

## On NixOS

The flake exposes a NixOS module that runs modlet as a systemd service:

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

| Option                 | Sets                     |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | Other keys of `modlet.toml` |

`settings` writes the keys the other options don't cover to the `modlet.toml` the service reads, as in `settings.database.url = "…"`. That file goes to the Nix store, so secrets belong in `secretsFile`.

`secretsFile` is an environment file holding `MODLET_DATABASE_URL` and `MODLET_ENCRYPTION_KEY`. systemd loads it when the service starts, so it never passes through the Nix store, and it works with secret managers such as sops-nix. The module also puts `modlet` on the system's `PATH`, for [`modlet token create`](authentication.md).
