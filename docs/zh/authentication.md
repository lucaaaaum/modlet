---
title: 认证
description: API 令牌、决定每个令牌能做什么的权限组，以及如何签发第一个令牌和如何吊销令牌。
---

除 `/ping`、`/docs` 和 OpenAPI 规范外，所有请求都需要 API 令牌：

```http
Authorization: Bearer modlet_…
```

令牌缺失、未知、过期或已吊销，都会得到同样的 `401`。 如果令牌所属的组缺少某个操作所需的权限，会得到 `403`。

## 第一个令牌

API 无法给一个令牌都没有的人签发令牌，因此第一个令牌由 `modlet` 二进制文件签发，使用与 API 相同的数据库：

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

它属于 `administrator` 组，可以做任何事；用 `-group` 可将其放入其他组。 如果哪天丢失了所有令牌，也用同样的命令。

## 更多令牌

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "group": "moderation", "expires_in_days": 90 }'
```

| 字段              | 说明                                                             |
| ----------------- | ---------------------------------------------------------------- |
| `name`            | 令牌签发给谁。唯一；仅限小写字母、数字、`-` 和 `_`。             |
| `group`           | 令牌所属的[权限组](#权限组)。                                      |
| `expires_in_days` | 距离过期的天数，范围 1 到 3650。                                 |
| `never_expires`   | 设为 `true` 表示永不过期。与 `expires_in_days` 二选一，不能同时使用。 |

响应在 `token` 中返回令牌，且只显示这一次：modlet 只保存它的 SHA-256 哈希，从不保存令牌本身。

`GET /tokens` 和 `GET /tokens/{id}` 列出令牌及其所属组，不包含密钥。每个令牌的 `last_used_at` 表示最近一次携带它的请求的时间，误差约一分钟，便于找出已无人使用的令牌。

## 权限组

组决定其令牌能做什么，每个令牌恰好属于一个组。多个令牌可以共用一个组：例如，同一个 modlet 审核的每个平台各用一个令牌，全部放在 `moderation` 中，每个都可以单独吊销。

权限由资源和操作组成，操作为 `read` 或 `write`，例如 `reports:write`。对资源的写权限包含读权限。

| 资源          | `read`                          | `write`                                       |
| ------------- | ------------------------------- | --------------------------------------------- |
| `reports`     | Report 及其尝试                 | 注册和重新处理                                |
| `reviews`     | Review                          | —                                             |
| `providers`   | 提供商                          | 添加和修改                                    |
| `profiles`    | 配置档                          | 添加和修改                                    |
| `mcp_servers` | MCP 服务器                      | 添加和修改                                    |
| `webhooks`    | Webhook                         | 添加和修改                                    |
| `tokens`      | 令牌                            | 签发和吊销                                    |
| `groups`      | 组                              | 添加、修改和删除                              |

modlet 自带四个组，不能修改或删除：

| 组              | 权限                                               | 适用于                                |
| --------------- | -------------------------------------------------- | ------------------------------------- |
| `administrator` | 全部                                               | 运维 modlet 的人                      |
| `moderation`    | `reports:write`、`reviews:read`                    | 发送 report 的平台                    |
| `read`          | 所有 `read`                                        | 仪表盘和审计                          |
| `maintenance`   | `reports:write`、`settings:write` 和所有 `read`    | 负责整理 report 的人                  |

用 `POST /groups` 创建你自己的组：

```sh
curl http://localhost:8080/groups \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "dashboard", "description": "实时查看审核情况", "permissions": ["reports:read", "reviews:read", "webhooks:read"] }'
```

`GET /groups` 和 `GET /groups/{id}` 列出组，`PATCH /groups/{id}` 一次性修改组内所有令牌的 `description` 和 `permissions`，`DELETE /groups/{id}` 删除没有任何令牌（包括已吊销的）属于它的组（否则返回 `409`）。

令牌永远不能分发超过自身拥有的权限：签发令牌、吊销令牌，以及创建、修改或删除组，都要求发起请求的令牌拥有该组授予的全部权限，否则返回 `403`。因此，能写令牌的令牌无法给自己签发 `administrator`。

## 吊销

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

吊销是永久的：已吊销的令牌不能恢复为有效，因为令牌被吊销往往是因为它泄露了。请改为签发一个新令牌。
