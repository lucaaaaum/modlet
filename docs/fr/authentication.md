---
title: Authentification
description: Les jetons d’API, les groupes de permissions qui disent ce que chacun peut faire, comment émettre le premier et comment les révoquer.
---

Toute requête, sauf `/ping`, `/docs` et la spécification OpenAPI, demande un jeton d’API :

```http
Authorization: Bearer modlet_…
```

Un jeton absent, inconnu, expiré ou révoqué reçoit le même `401`. Un jeton dont le groupe n’a pas la permission qu’exige une opération reçoit `403`.

## Le premier jeton

L’API ne peut pas émettre de jeton pour quelqu’un qui n’en a aucun, alors le premier vient du binaire `modlet`, sur la même base que l’API :

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Il appartient au groupe `administrator`, qui peut tout faire ; `-group` le place dans un autre. Utilisez la même commande si vous perdez un jour tous vos jetons.

## Les jetons suivants

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "group": "moderation", "expires_in_days": 90 }'
```

| Champ             | Description                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | À qui est destiné le jeton. Unique ; minuscules, chiffres, `-` et `_`.      |
| `group`           | Le [groupe de permissions](#groupes-de-permissions) du jeton.               |
| `expires_in_days` | Nombre de jours avant expiration, de 1 à 3650.                              |
| `never_expires`   | `true` pour un jeton qui n’expire jamais. Donnez ce champ ou `expires_in_days`, pas les deux. |

La réponse porte le jeton dans `token`. Il n’est affiché qu’à ce moment-là : modlet en garde un hash SHA-256, jamais le jeton lui-même.

`GET /tokens` et `GET /tokens/{id}` les listent, avec leur groupe et sans le secret. Leur `last_used_at` indique quand une requête est arrivée pour la dernière fois avec chacun, à une minute près environ, pour repérer les jetons que plus personne n’utilise.

## Groupes de permissions

Un groupe dit ce que ses jetons peuvent faire, et chaque jeton appartient à exactement un groupe. Plusieurs jetons peuvent partager un groupe : par exemple, un jeton par plateforme modérée par le même modlet, tous dans `moderation`, chacun révocable séparément.

Une permission est une ressource et une action, `read` ou `write`, comme `reports:write`. Écrire une ressource inclut la lire.

| Ressource     | `read`                          | `write`                                       |
| ------------- | ------------------------------- | --------------------------------------------- |
| `reports`     | Les reports et leurs tentatives | Les enregistrer et les retraiter              |
| `reviews`     | Les reviews                     | —                                             |
| `providers`   | Les fournisseurs                | Les ajouter et les modifier                   |
| `profiles`    | Les profils                     | Les ajouter et les modifier                   |
| `mcp_servers` | Les serveurs MCP                | Les ajouter et les modifier                   |
| `webhooks`    | Les webhooks                    | Les ajouter et les modifier                   |
| `tokens`      | Les jetons                      | Les émettre et les révoquer                   |
| `groups`      | Les groupes                     | Les ajouter, les modifier et les supprimer    |

modlet fournit quatre groupes, qui ne peuvent être ni modifiés ni supprimés :

| Groupe          | Permissions                                        | Pour                                  |
| --------------- | -------------------------------------------------- | ------------------------------------- |
| `administrator` | Tout                                               | Qui exploite modlet                   |
| `moderation`    | `reports:write`, `reviews:read`                    | Une plateforme qui envoie des reports |
| `read`          | Tous les `read`                                    | Tableaux de bord et audit             |
| `maintenance`   | `reports:write`, `settings:write` et tous les `read` | Qui tient les reports en ordre      |

Créez les vôtres avec `POST /groups` :

```sh
curl http://localhost:8080/groups \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "dashboard", "description": "Vue en direct de la modération", "permissions": ["reports:read", "reviews:read", "webhooks:read"] }'
```

`GET /groups` et `GET /groups/{id}` les listent, `PATCH /groups/{id}` modifie la `description` et les `permissions` de tous les jetons du groupe à la fois, et `DELETE /groups/{id}` supprime un groupe auquel aucun jeton n’appartient, même révoqué (sinon `409`).

Un jeton ne donne jamais plus qu’il n’a : émettre un jeton, en révoquer un, et créer, modifier ou supprimer un groupe exigent que le jeton de la requête ait toutes les permissions que le groupe accorde, sinon ils reçoivent `403`. Ainsi, un jeton qui peut écrire des jetons ne peut pas s’émettre un `administrator`.

## Révoquer

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

La révocation est définitive : un jeton révoqué ne peut pas redevenir actif, puisqu’on révoque un jeton parce qu’il a fuité. Émettez-en un nouveau à la place.
