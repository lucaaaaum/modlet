---
title: 认证
description: API 令牌：如何签发第一个令牌，以及如何吊销令牌。
---

除 `/ping`、`/docs` 和 OpenAPI 规范外，所有请求都需要 API 令牌：

```http
Authorization: Bearer modlet_…
```

令牌缺失、未知、过期或已吊销，都会得到同样的 `401`。

## 第一个令牌

API 无法给一个令牌都没有的人签发令牌，因此第一个令牌由 `modlet` 二进制文件签发，使用与 API 相同的数据库：

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

如果哪天丢失了所有令牌，也用同样的命令。

## 更多令牌

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| 字段              | 说明                                                             |
| ----------------- | ---------------------------------------------------------------- |
| `name`            | 令牌签发给谁。唯一；仅限小写字母、数字、`-` 和 `_`。             |
| `expires_in_days` | 距离过期的天数，范围 1 到 3650。                                 |
| `never_expires`   | 设为 `true` 表示永不过期。与 `expires_in_days` 二选一，不能同时使用。 |

响应在 `token` 中返回令牌，且只显示这一次：modlet 只保存它的 SHA-256 哈希，从不保存令牌本身。

`GET /tokens` 和 `GET /tokens/{id}` 列出令牌，不包含密钥。

## 吊销

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

吊销是永久的：已吊销的令牌不能恢复为有效，因为令牌被吊销往往是因为它泄露了。请改为签发一个新令牌。
