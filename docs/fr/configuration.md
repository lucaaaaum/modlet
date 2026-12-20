---
title: Configuration
description: Les variables d’environnement que lit modlet, et le module NixOS.
---

modlet lit ses réglages dans des variables d’environnement. Une valeur qu’il ne peut pas utiliser l’empêche de démarrer, avec la raison, plutôt que de tourner avec une valeur par défaut que vous n’avez pas choisie.

| Variable                 | Par défaut                                                           | Description                                                                                                                      |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Chaîne de connexion PostgreSQL. modlet migre le schéma au démarrage.                                                             |
| `ENCRYPTION_KEY` | | Obligatoire. 32 octets aléatoires en base64, comme la sortie de `openssl rand -base64 32`, qui chiffrent les clés d’API des fournisseurs dans la base de données. Conservez-la : si elle change, redéfinissez l’`api_key` de chaque fournisseur. |
| `PORT`                   | `8080`                                                               | Port sur lequel l’API écoute, de 1 à 65535.                                                                                      |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | Si les signalements reçoivent la [protection contre l’injection de prompt](reports.md#la-protection-contre-linjection-de-prompt) quand ni leur enregistrement ni leur profil ne choisissent. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | Le temps laissé aux modérations en cours pour finir quand modlet s’arrête, en durée Go comme `60s` ou `2m`.                      |
| `SWEEP_INTERVAL`         | `1m`                                                                 | La fréquence à laquelle modlet cherche les signalements dont la modération a été abandonnée et les marque `failed`, en durée Go comme `1m`. |

## À l’arrêt

Sur `SIGINT` ou `SIGTERM`, modlet cesse d’accepter des requêtes, termine celles qui sont ouvertes et laisse `JOB_GRACE_PERIOD` aux modérations en cours pour finir. Celles qui tournent encore sont alors annulées et relancées au démarrage suivant. Un second signal l’arrête aussitôt.

## Sous NixOS

Le flake expose un module NixOS qui fait tourner modlet comme service systemd :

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

| Option                 | Définit                  |
| ---------------------- | ------------------------ |
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` est un fichier d’environnement contenant `DATABASE_URL` et `ENCRYPTION_KEY`. systemd le charge au démarrage du service : il ne passe jamais par le Nix store, et il fonctionne avec des gestionnaires de secrets comme sops-nix. Le module ajoute aussi `modlet` au `PATH` du système, pour [`modlet token create`](authentication.md).
