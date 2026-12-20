---
title: Authentication
description: API tokens, how to issue the first one and how to revoke them.
---

Every request but `/ping`, `/docs` and the OpenAPI spec needs an API token:

```http
Authorization: Bearer modlet_…
```

A missing, unknown, expired or revoked token gets the same `401`.

## The first token

The API can't issue a token to someone who has none, so the first one comes from the `modlet` binary, against the same database as the API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Use the same command if you ever lose every token.

## Further tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| Field             | Description                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Whom the token is for. Unique; lowercase letters, digits, `-` and `_`.      |
| `expires_in_days` | Days until it expires, from 1 to 3650.                                      |
| `never_expires`   | `true` for a token that never expires. Give this or `expires_in_days`, not both. |

The answer carries the token in `token`. It is shown only then: modlet keeps a SHA-256 hash of it, never the token itself.

`GET /tokens` and `GET /tokens/{id}` list them, without the secret.

## Revoking

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

Revocation is final: a revoked token can't be made active again, since tokens are revoked because they leaked. Issue a new one instead.
