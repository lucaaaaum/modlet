---
title: Webhook
description: 在举报被审查或失败时收到通知，并验证通知确实来自 modlet。
---

与其轮询，不如把平台的一个端点注册为 Webhook：举报被审查或失败时，modlet 会向它发送 POST 请求。

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url` 必须使用 `https`，本机地址可以使用 `http`。响应中带有 Webhook 的 `secret`，用于为每次投递签名。它只显示这一次，请妥善保存。

然后把 Webhook 的 Id 加入配置档案或举报的 `webhooks`。只有举报配置中的 Webhook 才会收到与它相关的通知。

## 事件

| 事件              | 触发时机                     | `data`               |
| ----------------- | ---------------------------- | -------------------- |
| `report.reviewed` | 智能体作出了裁决。           | `report` 和 `review` |
| `report.failed`   | 审核放弃了这条举报。         | `report`             |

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

`report` 和 `review` 的结构与 API 中相同。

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

## 修改 Webhook

- `PATCH /webhooks/{id}` 可以修改 `url`、`description` 和 `status`。`inactive` 的 Webhook 不会收到任何投递，即使是它启用期间提交的举报的事件。
- `POST /webhooks/{id}/rotate-secret` 签发一个新的密钥并返回它。旧密钥立即停止用于签名，包括重试中的投递，所以请随即更新你的平台。
