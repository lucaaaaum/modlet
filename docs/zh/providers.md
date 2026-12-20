---
title: 服务商
description: LLM API 上的账号，以及模型如何以服务商命名。
---

服务商是某个 LLM API 上的一个账号。模型总是以它所在的服务商命名，格式为 `provider/model`：如果服务商名为 `openai`，模型就是 `openai/gpt-5`。

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

| 字段          | 说明                                                                             |
| ------------- | -------------------------------------------------------------------------------- |
| `name`        | 唯一，创建后不能修改。仅限小写字母、数字、`-` 和 `_`；不能含斜杠，因为它是模型名的前缀。 |
| `kind`        | 它使用的 API，见下文。创建后不能修改。                                           |
| `base_url`    | 端点地址，不使用默认值时填写。                                                   |
| `api_key`     | 账号的密钥。只写：modlet 从不返回它，只返回 `has_api_key`。 使用 `MODLET_ENCRYPTION_KEY` 加密存储。 |
| `description` | 自由文本。                                                                       |

## 类型

| 类型            | `api_key` | `base_url`                                        |
| --------------- | --------- | ------------------------------------------------- |
| `openai`        | 必填      | 可选                                              |
| `anthropic`     | 必填      | 可选                                              |
| `google`        | 必填      | 可选                                              |
| `openrouter`    | 必填      | 可选                                              |
| `ollama`        | 可选      | 服务器根地址；默认 `http://localhost:11434`       |
| `openai_compat` | 可选      | 必填：任何兼容 OpenAI API 的服务器                |

模型是服务商自己的标识符，位于第一个斜杠之后，因此它本身可以包含斜杠：`openrouter/anthropic/claude-sonnet-5-5`。

## 推理强度

配置档案和举报可以指定推理强度（`effort`）：`none`、`minimal`、`low`、`medium`、`high`、`xhigh` 或 `max`。服务商没有某个级别时，会使用它最接近的级别；例如 Anthropic 没有 `none` 和 `minimal`，两者都会变成 `low`。不填写则使用服务商的默认值。

## 修改服务商

`PATCH /ai/providers/{id}` 可以修改 `description`、`base_url`（空字符串恢复默认值）、`api_key` 和 `status`。服务商永远不会被删除，因为用它审核过的举报仍然指向它：请把它的 `status` 改为 `inactive`，需要它的审核会立即失败，而不是不断重试。
