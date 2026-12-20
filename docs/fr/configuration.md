---
title: Configuration
description: Le fichier de configuration et les variables d’environnement que lit modlet, et le module NixOS.
---

modlet lit ses réglages dans un fichier de configuration, `modlet.toml`, et dans des variables d’environnement, qui remplacent les clés du fichier. Une valeur qu’il ne peut pas utiliser, ou une clé qu’il ne connaît pas, l’empêche de démarrer, en indiquant pourquoi, plutôt que de tourner avec une valeur par défaut que vous n’avez pas choisie.

| Variable                 | Clé | Par défaut                                                           | Description                                                                                                                      |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Chaîne de connexion PostgreSQL. modlet migre le schéma au démarrage.                                                             |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | Obligatoire. 32 octets aléatoires en base64, comme la sortie de `openssl rand -base64 32`, qui chiffrent les clés d’API des fournisseurs dans la base de données. Conservez-la : si elle change, redéfinissez l’`api_key` de chaque fournisseur. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | Port sur lequel l’API écoute, de 1 à 65535.                                                                                      |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | prompt intégré | Le system prompt des signalements dont l’enregistrement et le profil n’en donnent aucun. Modifiable aussi par l’[API](#modifier-les-réglages-par-lapi). |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Si les signalements reçoivent la [protection contre l’injection de prompt](reports.md#la-protection-contre-linjection-de-prompt) quand ni leur enregistrement ni leur profil ne choisissent. Modifiable aussi par l’[API](#modifier-les-réglages-par-lapi). |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | Le temps laissé aux modérations en cours pour finir quand modlet s’arrête, en durée Go comme `60s` ou `2m`.                      |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | La fréquence à laquelle modlet cherche les signalements dont la modération a été abandonnée et les marque `failed`, en durée Go comme `1m`. |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | Nombre de jours pendant lesquels les signalements dont l’avis le plus récent est `positive` sont conservés, de 0 à 3650 ; `0` les conserve pour toujours. Voir [rétention](reports.md#rétention). Se modifie aussi par l’[API](#modifier-les-réglages-par-lapi). |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | De même, pour les signalements dont l’avis le plus récent est `negative`. |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | De même, pour les signalements dont l’avis le plus récent est `inconclusive`. |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | De même, pour les signalements `failed` et `canceled`, qui n’ont pas d’avis. |

## Le fichier de configuration

modlet cherche `modlet.toml` dans le répertoire courant, puis dans `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` et `/etc/modlet/`, et lit le premier qu’il trouve ; `MODLET_CONFIG_FILE` en désigne un autre à la place. Toutes les clés sont facultatives :

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

Le `modlet.example.toml` du dépôt liste toutes les clés avec leur valeur par défaut. Gardez les secrets, comme l’URL de la base de données, dans l’environnement plutôt que dans le fichier.

## Modifier les réglages par l’API

`moderation.default_system_prompt` et `moderation.prompt_injection_guard` peuvent aussi changer pendant que modlet tourne, via `GET` et `PATCH /system/settings` :

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "Vous modérez un forum de cuisine. …" } }'
```

`GET` montre chaque réglage avec sa `value` et s’il est `locked`. Un réglage fixé par le fichier de configuration ou l’environnement est verrouillé : le modifier répond `409 Conflict` et ne change rien, pour qu’un déploiement déclaratif reste la source de vérité. Un signalement prend ces réglages lors de son enregistrement, si ni son enregistrement ni son profil ne donnent les siens ; les signalements déjà enregistrés gardent les leurs.

Les durées de [rétention](reports.md#rétention) se modifient de la même façon, sous `retention`, comme dans `{ "retention": { "negative_days": 30 } }`, et s’appliquent dès le prochain passage, qui a lieu toutes les heures.

## À l’arrêt

Sur `SIGINT` ou `SIGTERM`, modlet cesse d’accepter des requêtes, termine celles qui sont ouvertes et laisse `MODLET_JOB_GRACE_PERIOD` aux modérations en cours pour finir. Celles qui tournent encore sont alors annulées et relancées au démarrage suivant. Un second signal l’arrête aussitôt.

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
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | Les autres clés de `modlet.toml` |

`settings` écrit les clés que les autres options ne couvrent pas dans le `modlet.toml` que lit le service, comme `settings.database.url = "…"`. Ce fichier va dans le Nix store : les secrets ont leur place dans `secretsFile`.

`promptInjectionGuard` vaut null par défaut, ce qui laisse la protection à l’API ; toute option ou clé de `settings` que vous définissez verrouille son réglage.

`secretsFile` est un fichier d’environnement contenant `MODLET_DATABASE_URL` et `MODLET_ENCRYPTION_KEY`. systemd le charge au démarrage du service : il ne passe jamais par le Nix store, et il fonctionne avec des gestionnaires de secrets comme sops-nix. Le module ajoute aussi `modlet` au `PATH` du système, pour [`modlet token create`](authentication.md).
