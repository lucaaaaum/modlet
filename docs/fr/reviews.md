---
title: Avis
description: Le verdict, ses résumés et des champs supplémentaires définis par votre plateforme.
---

Un avis est le verdict de l’agent sur un signalement. Un signalement en a un par modération réussie : généralement un seul, davantage quand il a été [retraité](reports.md#retraitement).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "report_summary": "Une annonce vendant un iPhone 17 Pro neuf sous blister pour 90 €.",
  "review_summary": "Le prix est une fraction de celui du marché, et le compte du vendeur a deux jours, avec trois annonces retirées pour le même schéma.",
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Champ            | Description                                                                 |
| ---------------- | --------------------------------------------------------------------------- |
| `status`         | `positive` (le signalement est fondé), `negative` (il ne l’est pas) ou `inconclusive`. |
| `report_summary` | Ce qui a été signalé, en 500 octets au plus.                                |
| `review_summary` | Pourquoi l’agent a tranché ainsi, en 500 octets au plus.                    |
| `attempt_id`     | La [tentative](reports.md#tentatives-et-échecs) qui l’a produit, dont les appels d’outils MCP ont mené au verdict. |
| `extra`          | Les champs supplémentaires, quand la configuration du signalement les demande. |

`GET /reviews/{id}` renvoie un avis, et `GET /reviews` les liste, filtrés par `report_id` si vous le souhaitez. Les listes acceptent `limit` (de 1 à 100, 20 par défaut) et `offset`, et répondent `total_count` et `items`.

## Champs supplémentaires

Un verdict ne suffit souvent pas : votre plateforme peut vouloir une gravité sur sa propre échelle, une catégorie ou les mots qui ont enfreint une règle. Décrivez ces champs dans un `extra_review_schema`, sur un profil ou dans la configuration d’un signalement, et chaque avis les renvoie dans `extra` :

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "action": {
      "type": "string",
      "enum": ["none", "warn", "remove", "remove_and_suspend"],
      "description": "Ce que la plateforme doit faire du contenu"
    },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

```json
"extra": { "severity": "high", "action": "remove_and_suspend", "swears": [] }
```

Le schéma est un sous-ensemble de JSON Schema :

- `type` : `object`, `array`, `string`, `number`, `integer` ou `boolean` ;
- `description`, que le modèle lit : servez-vous-en pour dire ce que signifie un champ ;
- `properties` pour les objets, `items` pour les tableaux ;
- `enum`, `minimum` / `maximum` et `minLength` / `maxLength`.

Il s’imbrique sur 5 niveaux au plus et compte 100 propriétés au plus en tout. **Toutes les propriétés sont obligatoires** : le modèle les remplit toujours toutes, puisque certains fournisseurs refusent les champs facultatifs ; il n’y a donc pas de mot-clé `required`. Quand un champ peut ne pas s’appliquer, indiquez dans sa `description` ce que le modèle doit renvoyer dans ce cas, comme une chaîne ou une liste vide. Une réponse qui ne respecte pas le schéma fait échouer la tentative.
