---
title: 审查
description: 裁决、裁决摘要，以及由你的平台定义的额外字段。
---

审查是智能体对一条举报的裁决。每次成功的审核都会产生一条审查：通常只有一条，举报被[重新处理](reports.md#重新处理)后会有多条。

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "report_summary": "一件以 900 元出售全新未拆封 iPhone 17 Pro 的商品。",
  "review_summary": "价格只有市场价的零头，卖家账号注册仅两天，已有三件商品因同样的模式被下架。",
  "created_at": "2026-12-19T18:32:04Z"
}
```

| 字段             | 说明                                                                    |
| ---------------- | ----------------------------------------------------------------------- |
| `status`         | `positive`（举报成立）、`negative`（举报不成立）或 `inconclusive`。     |
| `report_summary` | 被举报的内容，最多 500 字节。                                           |
| `review_summary` | 智能体作出该裁决的理由，最多 500 字节。                                 |
| `attempt_id`     | 产生这条审查的[尝试](reports.md#尝试与失败)，其中的 MCP 工具调用促成了裁决。 |
| `extra`          | 额外字段，在举报的配置要求时返回。                                      |

`GET /reviews/{id}` 返回一条审查，`GET /reviews` 列出审查，可以按 `report_id` 过滤。列表接受 `limit`（1 到 100，默认 20）和 `offset`，返回 `total_count` 和 `items`。

## 额外字段

很多时候仅有裁决是不够的：你的平台可能需要按自己的标准给出严重程度、分类，或者违规的具体词语。在配置档案或举报配置的 `extra_review_schema` 中描述这些字段，每条审查都会在 `extra` 中返回它们：

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "action": {
      "type": "string",
      "enum": ["none", "warn", "remove", "remove_and_suspend"],
      "description": "平台应该如何处理该内容"
    },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

```json
"extra": { "severity": "high", "action": "remove_and_suspend", "swears": [] }
```

该结构是 JSON Schema 的一个子集：

- `type`：`object`、`array`、`string`、`number`、`integer` 或 `boolean`；
- `description`，模型会读取它，所以用它来说明字段的含义；
- 对象使用 `properties`，数组使用 `items`；
- `enum`、`minimum` / `maximum` 和 `minLength` / `maxLength`。

最多嵌套 5 层，总共最多 100 个属性。**所有属性都是必填的**：由于有些服务商不接受可选字段，模型总是会填写全部属性，因此没有 `required` 关键字。如果某个字段可能不适用，请在它的 `description` 中说明这种情况下模型应返回什么，例如空字符串或空列表。不符合该结构的回答会导致本次尝试失败。
