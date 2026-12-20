---
title: 快速上手
description: 运行 modlet，签发令牌，审核第一条举报。
---

本页将在你的机器上运行 modlet，并从头到尾审核一条举报。

## 1. 获取二进制文件

从[最新版本](https://github.com/lucaaaaum/modlet/releases/latest)下载适合你系统的二进制文件（`x86_64-linux` 或 `aarch64-linux`），或者从源码构建：

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

在 NixOS 上请改用模块，参见[配置](configuration.md#在-nixos-上)。

## 2. 启动

modlet 需要一个 PostgreSQL 数据库。它会在启动时自行创建并迁移数据库结构。

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` 用于在数据库中加密提供方的 API 密钥。用 `openssl rand -base64 32` 生成一次并妥善保留：用它加密的密钥无法用另一个解读。

API 监听 `8080` 端口。`GET /ping` 不需要令牌，可以用来确认服务已启动。其他设置见[配置](configuration.md)。

## 3. 签发令牌

其他所有请求都需要 API 令牌。没有令牌时 API 无法签发第一个令牌，因此由二进制文件直接写入数据库：

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

令牌只显示一次。请妥善保存：modlet 只保留它的哈希值。 它属于 `administrator` 组，可以做任何事；请给你的平台签发权限更窄的[组](authentication.md#权限组)的令牌。

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. 注册服务商

服务商是某个 LLM API 上的账号。它的 `name` 会作为之后所选模型的前缀。

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

其他类型（包括 Ollama 和任何兼容 OpenAI 的服务器）见[服务商](providers.md)。

## 5. 提交举报

举报在 `payload` 中携带被举报的内容（任意结构），以及审核它所用的配置。这里使用内联配置，并要求智能体在 `explanation` 中解释它的裁决；对于需要多次使用的配置，请创建[配置档案](profiles.md)并传入它的 Id。

```sh
curl http://localhost:8080/reports \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "configuration": {
      "model": "openai/gpt-5",
      "extra_review_schema": {
        "type": "object",
        "properties": {
          "explanation": { "type": "string", "description": "你作出该裁决的理由，用一两句话说明" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "这里没人欢迎你。下线吧，永远别回来。"
    }
  }'
```

返回的是这条举报，状态为 `pending`：

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. 读取裁决

智能体完成后，举报变为 `reviewed`，它的审查中包含裁决：

```sh
curl "http://localhost:8080/reviews?report_id=019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04" \
  -H "Authorization: Bearer $MODLET_TOKEN"
```

```json
{
  "total_count": 1,
  "items": [
    {
      "status": "positive",
      "extra": {
        "explanation": "该评论只是带着敌意针对一位用户，没有其他内容，属于骚扰。"
      },
      …
    }
  ]
}
```

裁决总会返回；`explanation` 会返回，是因为这条举报要求了它。你的平台需要的任何字段都可以用同样的方式要求；参见[审查](reviews.md#额外字段)。

轮询也可以，但平台通常更希望收到通知：注册一个 [Webhook](webhooks.md)，并把它加入举报的 `webhooks`。
