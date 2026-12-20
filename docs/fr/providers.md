---
title: Fournisseurs
description: Les comptes sur des API de LLM, et comment les modèles portent leur nom.
---

Un fournisseur est un compte sur une API de LLM. Les modèles portent toujours le nom du fournisseur sur lequel ils tournent, sous la forme `provider/model` : avec un fournisseur nommé `openai`, `openai/gpt-5`.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

| Champ         | Description                                                                                           |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| `name`        | Unique, et ne peut plus changer. Minuscules, chiffres, `-` et `_` : pas de barre oblique, puisqu’il préfixe les noms de modèle. |
| `kind`        | L’API qu’il parle ; voir plus bas. Ne peut plus changer.                                              |
| `base_url`    | L’endpoint, quand ce n’est pas celui par défaut.                                                      |
| `api_key`     | La clé du compte. En écriture seule : modlet ne la renvoie jamais, seulement `has_api_key`. Stockée chiffrée avec `MODLET_ENCRYPTION_KEY`. |
| `description` | Texte libre.                                                                                          |

## Types

| Type            | `api_key`    | `base_url`                                                   |
| --------------- | ------------ | ------------------------------------------------------------ |
| `openai`        | Obligatoire  | Facultative                                                  |
| `anthropic`     | Obligatoire  | Facultative                                                  |
| `google`        | Obligatoire  | Facultative                                                  |
| `openrouter`    | Obligatoire  | Facultative                                                  |
| `ollama`        | Facultative  | La racine du serveur ; par défaut `http://localhost:11434`   |
| `openai_compat` | Facultative  | Obligatoire : tout serveur qui parle l’API d’OpenAI          |

Le modèle est l’identifiant propre au fournisseur, après la première barre oblique, et peut donc en contenir : `openrouter/anthropic/claude-sonnet-5-5`.

## Effort

Les profils et les signalements peuvent demander un niveau de raisonnement (`effort`) : `none`, `minimal`, `low`, `medium`, `high`, `xhigh` ou `max`. Un fournisseur qui n’a pas un niveau reçoit le plus proche qu’il possède ; par exemple, Anthropic n’a ni `none` ni `minimal`, qui deviennent donc `low`. Omettez-le pour la valeur par défaut du fournisseur.

## Modifier un fournisseur

`PATCH /ai/providers/{id}` modifie `description`, `base_url` (une chaîne vide rétablit la valeur par défaut), `api_key` et `status`. Un fournisseur n’est jamais supprimé, puisque les signalements modérés avec lui continuent d’y renvoyer : passez plutôt son `status` à `inactive`, et les modérations qui en ont besoin échouent aussitôt au lieu d’être relancées.
