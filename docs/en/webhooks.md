---
title: Webhooks
description: Get told about what happens to reports, and verify that it was modlet.
---

Instead of polling, register an endpoint of your platform as a webhook, and modlet posts to it when something happens to a report: it is registered, reviewed, fails, and more.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

The `url` must use `https`, or `http` on the local machine. The answer carries the webhook's `secret`, which signs every delivery. It is shown only then, so store it.

Then add the webhook's Id to a profile's or a report's `webhooks`, and it hears about those reports. Or create it with `"global": true` to hear about every report, as a dashboard would. A global webhook can't be added to a profile or a report, and the profiles it was added to before it became global keep it, without anything reaching it twice.

## Events

| Event | When | `data` |
| --- | --- | --- |
| `report.registered` | The report was registered. | `report` |
| `report.reviewed` | The agent reached a verdict. | `report` and `review` |
| `report.failed` | Moderation gave up on the report. | `report` |
| `report.canceled` | The report was canceled. | `report` |
| `report.reprocessed` | The report was put back to `pending`. | `report` |
| `attempt.finished` | An attempt ended, succeeded or failed. | `report` and `attempt` |
| `tool_call.finished` | The agent called an MCP tool. Told when its attempt ends, before `attempt.finished`. | `report`, `attempt` and `tool_call` |

A webhook receives `report.reviewed` and `report.failed`, unless it chooses its `events` when created or changed, such as `"events": ["attempt.finished", "tool_call.finished"]`.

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

`report`, `review`, `attempt` and `tool_call` have the same shapes as in the API.

## Verifying a delivery

Deliveries follow [Standard Webhooks](https://www.standardwebhooks.com), so its libraries verify them in most languages. Each one carries three headers:

| Header              | Value                                                                  |
| ------------------- | ---------------------------------------------------------------------- |
| `webhook-id`        | The event's Id, the same in every retry: use it to ignore duplicates.  |
| `webhook-timestamp` | When it was sent, in Unix seconds: reject old ones to stop replays.    |
| `webhook-signature` | `v1,` and an HMAC-SHA256, in base64, of `{id}.{timestamp}.{body}`.     |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

Verify the raw body, before parsing it: the signature covers the exact bytes modlet sent.

## Retries

Answer with any `2xx` to accept a delivery. Anything else, a timeout (15 seconds) or a redirect, which modlet doesn't follow, fails it, and it is retried with a growing delay. Each webhook gets its own delivery, so an endpoint that is down delays no other.

## Delivery history

modlet records every delivery and each attempt to post it, so you can check whether an event reached your platform.

- `GET /webhooks/{id}/deliveries` lists a webhook's deliveries, newest first. Filter them with `status` and `report_id`.
- `GET /webhooks/{id}/deliveries/{deliveryId}` adds the `body` exactly as it was sent and its `attempts`, each with the `response_status` your endpoint answered (absent when nothing came back, such as on a timeout) and, when it failed, the `error`.

A delivery's `status` is one of:

| Status      | Meaning                                                    |
| ----------- | ---------------------------------------------------------- |
| `pending`   | Not delivered yet; modlet is still trying.                 |
| `succeeded` | Your endpoint accepted it.                                 |
| `failed`    | modlet gave up after its last retry.                       |
| `skipped`   | The webhook was `inactive` when the delivery's turn came.  |

## Changing a webhook

- `PATCH /webhooks/{id}` changes the `url`, `description`, `status`, `global` and `events`; an empty `events` brings back the default two. An `inactive` webhook receives nothing, not even events of reports registered while it was active.
- `POST /webhooks/{id}/rotate-secret` issues a new secret and answers it. The old one stops signing at once, retries included, so update your platform right after.
