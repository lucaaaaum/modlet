---
title: Webhooks
description: Get told when a report is reviewed or fails, and verify that it was modlet.
---

Instead of polling, register an endpoint of your platform as a webhook, and modlet posts to it when a report is reviewed or fails.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

The `url` must use `https`, or `http` on the local machine. The answer carries the webhook's `secret`, which signs every delivery. It is shown only then, so store it.

Then add the webhook's Id to a profile's or a report's `webhooks`. Only the webhooks of a report's setup hear about it.

## Events

| Event             | When                                     | `data`               |
| ----------------- | ---------------------------------------- | -------------------- |
| `report.reviewed` | The agent reached a verdict.             | `report` and `review` |
| `report.failed`   | Moderation gave up on the report.        | `report`             |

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

`report` and `review` have the same shape as in the API.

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

## Changing a webhook

- `PATCH /webhooks/{id}` changes the `url`, `description` and `status`. An `inactive` webhook receives nothing, not even events of reports registered while it was active.
- `POST /webhooks/{id}/rotate-secret` issues a new secret and answers it. The old one stops signing at once, retries included, so update your platform right after.
