---
title: Webhook
description: 获知举报发生的各种事情，并验证通知确实来自 modlet。
---

与其轮询，不如把平台的一个端点注册为 Webhook：举报发生变化时（被注册、被审查、失败等），modlet 会向它发送 POST 请求。

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url` 必须使用 `https`，本机地址可以使用 `http`。响应中带有 Webhook 的 `secret`，用于为每次投递签名。它只显示这一次，请妥善保存。

然后把 Webhook 的 Id 加入配置档案或举报的 `webhooks`，它就会收到这些举报的通知。或者用 `"global": true` 创建它，以收到所有举报的通知，就像仪表盘那样。全局 Webhook 不能加入配置档案或举报；在它变为全局之前就已加入它的配置档案会保留它，但同一事件不会发送两次。

## 事件

| 事件 | 触发时机 | `data` |
| --- | --- | --- |
| `report.registered` | 举报已注册。 | `report` |
| `report.reviewed` | 代理已给出裁决。 | `report` 和 `review` |
| `report.failed` | 审核放弃了该举报。 | `report` |
| `report.canceled` | 举报已取消。 | `report` |
| `report.reprocessed` | 举报已重新设为 `pending`。 | `report` |
| `attempt.finished` | 一次尝试结束，无论成功还是失败。 | `report` 和 `attempt` |
| `tool_call.finished` | 代理调用了一个 MCP 工具。在其尝试结束时、`attempt.finished` 之前通知。 | `report`, `attempt` 和 `tool_call` |

Webhook 默认接收 `report.reviewed` 和 `report.failed`，除非在创建或修改时选择自己的 `events`，例如 `"events": ["attempt.finished", "tool_call.finished"]`。

```json
{
  "type": "report.reviewed",
  "timestamp": "2026-12-19T18:32:04Z",
  "data": {
    "report": { "id": "019f3b01-…", "status": "reviewed", "payload": { … }, … },
    "review": { "status": "positive", "extra": { "action": "remove_and_suspend" }, … }
  }
}
```

`report`、`review`、`attempt` 和 `tool_call` 的结构与 API 中相同。

## 验证投递

投递遵循 [Standard Webhooks](https://www.standardwebhooks.com) 规范，因此大多数语言都可以用它的库来验证。每次投递带有三个请求头：

| 请求头              | 值                                                                 |
| ------------------- | ------------------------------------------------------------------ |
| `webhook-id`        | 事件的 Id，每次重试都相同：用它来忽略重复投递。                    |
| `webhook-timestamp` | 发送时间，以 Unix 秒表示：拒绝过旧的投递以防止重放。               |
| `webhook-signature` | `v1,` 加上 `{id}.{timestamp}.{body}` 的 HMAC-SHA256（base64 编码）。 |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

请在解析之前验证原始请求体：签名覆盖的是 modlet 发送的确切字节。

## 重试

返回任意 `2xx` 即表示接受投递。其他任何响应、超时（15 秒）或重定向（modlet 不会跟随）都会使投递失败，并以逐渐增加的间隔重试。每个 Webhook 都有独立的投递，因此一个宕机的端点不会拖慢其他端点。

## 投递记录

modlet 会记录每次投递以及每次发送尝试，方便你确认某个事件是否已到达你的平台。

- `GET /webhooks/{id}/deliveries` 列出某个 Webhook 的投递，最新的在前。可用 `status` 和 `report_id` 筛选。
- `GET /webhooks/{id}/deliveries/{deliveryId}` 还会返回与发送时完全一致的 `body` 及其 `attempts`，每次尝试都带有你的端点返回的 `response_status`（没有收到任何响应时省略，例如超时），失败时还有 `error`。

投递的 `status` 为以下之一：

| 状态        | 含义                                  |
| ----------- | ------------------------------------- |
| `pending`   | 尚未投递；modlet 仍在尝试。           |
| `succeeded` | 你的端点已接受。                      |
| `failed`    | modlet 在最后一次重试后放弃。         |
| `skipped`   | 轮到它投递时，该 Webhook 为 `inactive`。 |

## 修改 Webhook

- `PATCH /webhooks/{id}` 可修改 `url`、`description`、`status`、`global` 和 `events`；空的 `events` 会恢复默认的两个事件。`inactive` 的 Webhook 不会收到任何内容，即使是它处于活动状态时注册的举报的事件。
- `POST /webhooks/{id}/rotate-secret` 签发一个新的密钥并返回它。旧密钥立即停止用于签名，包括重试中的投递，所以请随即更新你的平台。
