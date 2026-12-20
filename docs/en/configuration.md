---
title: Configuration
description: The environment variables modlet reads, and the NixOS module.
---

modlet reads its settings from environment variables. A value it can't use stops it at boot, with the reason, instead of running with a default you didn't choose.

| Variable                 | Default                                                              | Description                                                                                                                      |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL connection string. modlet migrates the schema at boot.                                                                |
| `PORT`                   | `8080`                                                               | Port the API listens on, from 1 to 65535.                                                                                        |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | Whether reports get the [prompt injection guard](reports.md#the-prompt-injection-guard) when neither their registration nor their profile chooses. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | How long running moderations get to finish when modlet stops, as a Go duration such as `60s` or `2m`.                            |
| `SWEEP_INTERVAL`         | `1m`                                                                 | How often modlet looks for reports whose moderation was given up on and marks them `failed`, as a Go duration such as `1m`. |

## Stopping

On `SIGINT` or `SIGTERM`, modlet stops taking requests, finishes the open ones, and gives the moderations already running `JOB_GRACE_PERIOD` to finish. Those still running then are cancelled and retried at the next start. A second signal stops it at once.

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` is an environment file holding `DATABASE_URL`. systemd loads it when the service starts, so it never passes through the Nix store, and it works with secret managers such as sops-nix. The module also puts `modlet` on the system's `PATH`, for [`modlet token create`](authentication.md).
