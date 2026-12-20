---
title: Autenticação
description: Tokens da API, os grupos de permissão que dizem o que cada um pode fazer, como emitir o primeiro e como revogá-los.
---

Toda requisição, exceto `/ping`, `/docs` e a especificação OpenAPI, precisa de um token da API:

```http
Authorization: Bearer modlet_…
```

Um token ausente, desconhecido, expirado ou revogado recebe o mesmo `401`. Um token cujo grupo não tem a permissão que uma operação exige recebe `403`.

## O primeiro token

A API não consegue emitir um token para quem não tem nenhum, então o primeiro vem do binário `modlet`, contra o mesmo banco da API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Ele pertence ao grupo `administrator`, que pode fazer tudo; `-group` o coloca em outro. Use o mesmo comando se um dia perder todos os tokens.

## Outros tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "group": "moderation", "expires_in_days": 90 }'
```

| Campo             | Descrição                                                                   |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Para quem é o token. Único; letras minúsculas, dígitos, `-` e `_`.          |
| `group`           | O [grupo de permissão](#grupos-de-permissão) do token.                       |
| `expires_in_days` | Dias até expirar, de 1 a 3650.                                              |
| `never_expires`   | `true` para um token que nunca expira. Informe este ou `expires_in_days`, não os dois. |

A resposta traz o token em `token`. Ele só aparece nesse momento: o modlet guarda um hash SHA-256 dele, nunca o próprio token.

`GET /tokens` e `GET /tokens/{id}` os listam, com o grupo e sem o segredo. O `last_used_at` de cada um diz quando uma requisição chegou com ele pela última vez, com cerca de um minuto de atraso, para você achar tokens que ninguém usa mais.

## Grupos de permissão

Um grupo diz o que os seus tokens podem fazer, e cada token pertence a exatamente um. Vários tokens podem dividir um grupo: por exemplo, um token por plataforma moderada pelo mesmo modlet, todos em `moderation`, cada um revogável por conta própria.

Uma permissão é um recurso e uma ação, `read` ou `write`, como `reports:write`. Escrever um recurso inclui lê-lo.

| Recurso       | `read`                          | `write`                                       |
| ------------- | ------------------------------- | --------------------------------------------- |
| `reports`     | Reports e as suas tentativas    | Registrá-los e reprocessá-los                 |
| `reviews`     | Reviews                         | —                                             |
| `providers`   | Provedores                      | Adicioná-los e alterá-los                     |
| `profiles`    | Perfis                          | Adicioná-los e alterá-los                     |
| `mcp_servers` | Servidores MCP                  | Adicioná-los e alterá-los                     |
| `webhooks`    | Webhooks                        | Adicioná-los e alterá-los                     |
| `tokens`      | Tokens                          | Emiti-los e revogá-los                        |
| `groups`      | Grupos                          | Adicioná-los, alterá-los e apagá-los          |

O modlet vem com quatro grupos, que não podem ser alterados nem apagados:

| Grupo           | Permissões                                         | Para                                  |
| --------------- | -------------------------------------------------- | ------------------------------------- |
| `administrator` | Tudo                                               | Quem opera o modlet                   |
| `moderation`    | `reports:write`, `reviews:read`                    | Uma plataforma que envia reports      |
| `read`          | Todo `read`                                        | Painéis e auditoria                   |
| `maintenance`   | `reports:write`, `settings:write` e todo `read`    | Quem mantém os reports em ordem       |

Crie os seus com `POST /groups`:

```sh
curl http://localhost:8080/groups \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "dashboard", "description": "Visão ao vivo da moderação", "permissions": ["reports:read", "reviews:read", "webhooks:read"] }'
```

`GET /groups` e `GET /groups/{id}` os listam, `PATCH /groups/{id}` altera a `description` e as `permissions` de todos os tokens do grupo de uma vez, e `DELETE /groups/{id}` apaga um grupo ao qual nenhum token pertence, nem os revogados (senão, `409`).

Um token nunca distribui mais do que tem: emitir um token, revogar um, e criar, alterar ou apagar um grupo exigem que o token da requisição tenha todas as permissões que o grupo concede, senão recebem `403`. Assim, um token que pode escrever tokens não consegue emitir para si um `administrator`.

## Revogando

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

A revogação é definitiva: um token revogado não volta a ficar ativo, já que tokens são revogados porque vazaram. Emita um novo no lugar.
