---
title: 配置档案
description: 命名的审核配置，提交举报时使用。
---

配置档案是一套命名的审核配置：使用哪个模型、如何推理、给它什么指令、可以使用哪些工具，以及谁会收到裁决。提交举报时传入它的 Id，就不必在每条举报中重复这些配置。

```sh
curl http://localhost:8080/ai/profiles \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "marketplace-listings",
    "model": "openai/gpt-5",
    "effort": "medium",
    "system_prompt": "你负责审核一个二手交易平台上的商品。…",
    "mcp_servers": ["019f3a1c-…"],
    "webhooks": ["019f3a2d-…"]
  }'
```

| 字段                     | 说明                                                                                 |
| ------------------------ | ------------------------------------------------------------------------------------ |
| `name`                   | 唯一；仅限小写字母、数字、`-` 和 `_`。                                               |
| `model`                  | `provider/model`；见[服务商](providers.md)。                                         |
| `effort`                 | `none` … `max`；不填写则使用服务商的默认值。                                         |
| `system_prompt`          | 模型在读到举报之前收到的指令。不填写则使用服务器的[默认系统提示词](configuration.md#通过-api-修改设置)。 |
| `prompt_injection_guard` | `true` 或 `false`；不填写则遵循服务器的[设置](configuration.md#通过-api-修改设置)。见[举报](reports.md#提示词注入防护)。 |
| `max_steps`              | 智能体在一次审核中最多调用模型的次数，范围 1 到 50，默认 10。                        |
| `mcp_servers`            | 智能体可以查询的 [MCP 服务器](mcp-servers.md)的 Id。                                 |
| `webhooks`               | 举报被审查或失败时收到通知的 [Webhook](webhooks.md) 的 Id。                          |
| `extra_review_schema`    | 每条审查都会带上的额外字段；见[审查](reviews.md#额外字段)。                          |
| `description`            | 自由文本。                                                                           |

## 配置档案不可修改

配置档案创建后，除 `description` 和 `status` 外的所有字段都固定不变，因此它始终描述用它审核过的举报。要修改配置，请创建一个新的配置档案，并通过 `PATCH /ai/profiles/{id}` 把旧档案的 `status` 改为 `inactive`：停用的配置档案不能用于新的举报。

单条举报仍然可以只为自己修改配置档案中的任意字段；见[举报](reports.md#审核配置)。
