---
title: Avis
description: Le verdict, et les champs supplémentaires que votre plateforme demande.
---

Un avis est le verdict de l’agent sur un signalement. Un signalement en a un par modération réussie : généralement un seul, davantage quand il a été [retraité](reports.md#retraitement).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "extra": {
    "report_summary": "Une annonce vendant un iPhone 17 Pro neuf sous blister pour 90 €.",
    "review_summary": "Le prix est une fraction de celui du marché, et le compte du vendeur a deux jours, avec trois annonces retirées pour le même schéma."
  },
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Champ        | Description                                                                 |
| ------------ | --------------------------------------------------------------------------- |
| `status`     | `positive` (le signalement est fondé), `negative` (il ne l’est pas) ou `inconclusive`. |
| `extra`      | Les [champs supplémentaires](#champs-supplémentaires), quand la configuration du signalement les demande. |
| `attempt_id` | La [tentative](reports.md#tentatives-et-échecs) qui l’a produit, dont les appels d’outils MCP ont mené au verdict. |

`GET /reviews/{id}` renvoie un avis, et `GET /reviews` les liste, filtrés par `report_id` si vous le souhaitez. Les listes acceptent `limit` (de 1 à 100, 20 par défaut) et `offset`, et répondent `total_count` et `items`.

## Champs supplémentaires

À lui seul, un avis n’est que le verdict. Tout ce que vous voulez savoir d’autre sur le signalement, vous le demandez : décrivez les champs dans un `extra_review_schema`, sur un profil ou dans la configuration d’un signalement, et chaque avis les renvoie dans `extra`. Vous ne payez que les champs que vous demandez.

### Résumés

La demande la plus courante est de savoir ce qui s’est passé : ce qui a été signalé, et pourquoi l’agent a tranché ainsi. Deux champs texte suffisent, et ce sont ceux que porte l’avis ci-dessus :

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "report_summary": {
      "type": "string",
      "description": "Ce qui a été signalé, en une ou deux phrases"
    },
    "review_summary": {
      "type": "string",
      "description": "Pourquoi vous êtes arrivé à ce verdict, en citant ce que les outils vous ont dit"
    }
  }
}
```

Nommez-les comme vous voulez, et servez-vous de la `description` pour dire leur longueur, la langue dans laquelle les écrire ou ce qu’ils doivent mentionner. Demandez la longueur là, plutôt qu’avec `maxLength` : un modèle compte mal les caractères, et une réponse qui dépasse un `maxLength` fait échouer la tentative.

### Les champs de votre plateforme

Un verdict ne suffit souvent pas pour agir : votre plateforme peut vouloir une gravité sur sa propre échelle, une catégorie ou les mots qui ont enfreint une règle. Demandez-les de la même façon, à côté des résumés ou à leur place :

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

### Le schéma

Le schéma est un sous-ensemble de JSON Schema :

- `type` : `object`, `array`, `string`, `number`, `integer` ou `boolean` ;
- `description`, que le modèle lit : servez-vous-en pour dire ce que signifie un champ ;
- `properties` pour les objets, `items` pour les tableaux ;
- `enum`, `minimum` / `maximum` et `minLength` / `maxLength`.

Il s’imbrique sur 5 niveaux au plus et compte 100 propriétés au plus en tout. **Toutes les propriétés sont obligatoires** : le modèle les remplit toujours toutes, puisque certains fournisseurs refusent les champs facultatifs ; il n’y a donc pas de mot-clé `required`. Quand un champ peut ne pas s’appliquer, indiquez dans sa `description` ce que le modèle doit renvoyer dans ce cas, comme une chaîne ou une liste vide. Une réponse qui ne respecte pas le schéma fait échouer la tentative.
