---
title: Authentication
description: API tokens, the permission groups that say what each one may do, how to issue the first one and how to revoke them.
---

Every request but `/ping`, `/docs` and the OpenAPI spec needs an API token:

```http
Authorization: Bearer modlet_…
```

A missing, unknown, expired or revoked token gets the same `401`. A token whose group lacks the permission an operation needs gets `403`.

## The first token

The API can't issue a token to someone who has none, so the first one comes from the `modlet` binary, against the same database as the API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

It belongs to the `administrator` group, which may do everything; `-group` puts it in another. Use the same command if you ever lose every token.

## Further tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "group": "moderation", "expires_in_days": 90 }'
```

| Field             | Description                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Whom the token is for. Unique; lowercase letters, digits, `-` and `_`.      |
| `group`           | The [permission group](#permission-groups) the token belongs to.            |
| `expires_in_days` | Days until it expires, from 1 to 3650.                                      |
| `never_expires`   | `true` for a token that never expires. Give this or `expires_in_days`, not both. |

The answer carries the token in `token`. It is shown only then: modlet keeps a SHA-256 hash of it, never the token itself.

`GET /tokens` and `GET /tokens/{id}` list them, with their group and without the secret. Their `last_used_at` tells when a request last came with each one, to within about a minute, so you can spot tokens nobody uses any more.

## Permission groups

A group says what its tokens may do, and each token belongs to exactly one. Several tokens can share a group: say, one token per platform moderated by the same modlet, all in `moderation`, each revocable on its own.

A permission is a resource and an action, `read` or `write`, such as `reports:write`. Writing a resource includes reading it.

| Resource      | `read`                          | `write`                                       |
| ------------- | ------------------------------- | --------------------------------------------- |
| `reports`     | Reports and their attempts      | Register and reprocess them                   |
| `reviews`     | Reviews                         | —                                             |
| `providers`   | Providers                       | Add and change them                           |
| `profiles`    | Profiles                        | Add and change them                           |
| `mcp_servers` | MCP servers                     | Add and change them                           |
| `webhooks`    | Webhooks                        | Add and change them                           |
| `tokens`      | Tokens                          | Issue and revoke them                         |
| `groups`      | Groups                          | Add, change and delete them                   |

modlet comes with four groups, which can't be changed or deleted:

| Group           | Permissions                                       | For                                   |
| --------------- | ------------------------------------------------- | ------------------------------------- |
| `administrator` | Everything                                        | Whoever runs modlet                   |
| `moderation`    | `reports:write`, `reviews:read`                   | A platform that sends reports         |
| `read`          | Every `read`                                      | Dashboards and auditing               |
| `maintenance`   | `reports:write`, `settings:write` and every `read` | Whoever keeps the reports tidy        |

Create your own with `POST /groups`:

```sh
curl http://localhost:8080/groups \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "dashboard", "description": "Live view of moderation", "permissions": ["reports:read", "reviews:read", "webhooks:read"] }'
```

`GET /groups` and `GET /groups/{id}` list them, `PATCH /groups/{id}` changes the `description` and the `permissions` of every token in the group at once, and `DELETE /groups/{id}` deletes a group no token belongs to, revoked ones included (`409` otherwise).

A token never hands out more than it has: issuing a token, revoking one, and creating, changing or deleting a group all need the requesting token to have every permission the group grants, or they get `403`. So a token that may write tokens can't issue itself an `administrator`.

## Revoking

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

Revocation is final: a revoked token can't be made active again, since tokens are revoked because they leaked. Issue a new one instead.
