---
title: Autenticação
description: Tokens da API, como emitir o primeiro e como revogá-los.
---

Toda requisição, exceto `/ping`, `/docs` e a especificação OpenAPI, precisa de um token da API:

```http
Authorization: Bearer modlet_…
```

Um token ausente, desconhecido, expirado ou revogado recebe o mesmo `401`.

## O primeiro token

A API não consegue emitir um token para quem não tem nenhum, então o primeiro vem do binário `modlet`, contra o mesmo banco da API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Use o mesmo comando se um dia perder todos os tokens.

## Outros tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| Campo             | Descrição                                                                   |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Para quem é o token. Único; letras minúsculas, dígitos, `-` e `_`.          |
| `expires_in_days` | Dias até expirar, de 1 a 3650.                                              |
| `never_expires`   | `true` para um token que nunca expira. Informe este ou `expires_in_days`, não os dois. |

A resposta traz o token em `token`. Ele só aparece nesse momento: o modlet guarda um hash SHA-256 dele, nunca o próprio token.

`GET /tokens` e `GET /tokens/{id}` os listam, sem o segredo.

## Revogando

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

A revogação é definitiva: um token revogado não volta a ficar ativo, já que tokens são revogados porque vazaram. Emita um novo no lugar.
