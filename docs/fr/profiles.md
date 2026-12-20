---
title: Profils
description: Des configurations de modération nommées, utilisées pour enregistrer des signalements.
---

Un profil est une configuration de modération nommée : le modèle, sa façon de raisonner, ce qu’on lui dit, les outils qu’il peut utiliser et qui est prévenu du verdict. Enregistrez les signalements avec son Id au lieu de répéter la configuration à chaque fois.

```sh
curl http://localhost:8080/ai/profiles \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "marketplace-listings",
    "model": "openai/gpt-5",
    "effort": "medium",
    "system_prompt": "Tu modères les annonces d’un site de vente d’occasion. …",
    "mcp_servers": ["forum"],
    "webhooks": ["019f3a2d-…"]
  }'
```

| Champ                    | Description                                                                                         |
| ------------------------ | --------------------------------------------------------------------------------------------------- |
| `name`                   | Unique ; minuscules, chiffres, `-` et `_`.                                                          |
| `model`                  | `provider/model` ; voir [Fournisseurs](providers.md).                                               |
| `effort`                 | `none` … `max` ; omettez-le pour la valeur par défaut du fournisseur.                              |
| `system_prompt`          | Ce que le modèle reçoit avant le signalement. Omettez-le pour le [system prompt par défaut](configuration.md#modifier-les-réglages-par-lapi) du serveur. |
| `prompt_injection_guard` | `true` ou `false` ; omettez-le pour suivre les [réglages](configuration.md#modifier-les-réglages-par-lapi) du serveur. Voir [Signalements](reports.md#la-protection-contre-linjection-de-prompt). |
| `max_steps`              | Nombre maximal d’appels au modèle par l’agent lors d’une modération, de 1 à 50. 10 par défaut.      |
| `mcp_servers`            | [Serveurs MCP](mcp-servers.md) que l’agent peut consulter, chacun par son Id ou son nom.            |
| `webhooks` | Ids des [webhooks](webhooks.md) avertis des événements des signalements, en plus des webhooks globaux, qui ne peuvent pas être listés. |
| `extra_review_schema`    | Champs supplémentaires que porte chaque avis ; voir [Avis](reviews.md#champs-supplémentaires).      |
| `description`            | Texte libre.                                                                                        |

## Les profils ne changent pas

Tout, sauf `description` et `status`, est figé une fois le profil créé : un profil décrit donc toujours les signalements modérés avec lui. Pour changer la configuration, créez un nouveau profil et passez le `status` de l’ancien à `inactive` avec `PATCH /ai/profiles/{id}` : un profil inactif ne peut pas servir à de nouveaux signalements.

Un signalement peut quand même changer n’importe quel champ de son profil pour lui seul ; voir [Signalements](reports.md#la-configuration-de-modération).
