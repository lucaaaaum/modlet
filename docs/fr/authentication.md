---
title: Authentification
description: Les jetons d’API, comment émettre le premier et comment les révoquer.
---

Toute requête, sauf `/ping`, `/docs` et la spécification OpenAPI, demande un jeton d’API :

```http
Authorization: Bearer modlet_…
```

Un jeton absent, inconnu, expiré ou révoqué reçoit le même `401`.

## Le premier jeton

L’API ne peut pas émettre de jeton pour quelqu’un qui n’en a aucun, alors le premier vient du binaire `modlet`, sur la même base que l’API :

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Utilisez la même commande si vous perdez un jour tous vos jetons.

## Les jetons suivants

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| Champ             | Description                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | À qui est destiné le jeton. Unique ; minuscules, chiffres, `-` et `_`.      |
| `expires_in_days` | Nombre de jours avant expiration, de 1 à 3650.                              |
| `never_expires`   | `true` pour un jeton qui n’expire jamais. Donnez ce champ ou `expires_in_days`, pas les deux. |

La réponse porte le jeton dans `token`. Il n’est affiché qu’à ce moment-là : modlet en garde un hash SHA-256, jamais le jeton lui-même.

`GET /tokens` et `GET /tokens/{id}` les listent, sans le secret.

## Révoquer

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

La révocation est définitive : un jeton révoqué ne peut pas redevenir actif, puisqu’on révoque un jeton parce qu’il a fuité. Émettez-en un nouveau à la place.
