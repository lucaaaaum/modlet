---
title: Reviews
description: The verdict, its summaries, and extra fields shaped by your platform.
---

A review is the agent's verdict on a report. A report has one for each successful moderation: usually one, more when it was [reprocessed](reports.md#reprocessing).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "report_summary": "A listing selling a sealed iPhone 17 Pro for R$ 900.",
  "review_summary": "The price is a fraction of the market's, and the seller's account is two days old with three listings taken down for the same pattern.",
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Field            | Description                                                                 |
| ---------------- | --------------------------------------------------------------------------- |
| `status`         | `positive` (the report is correct), `negative` (it isn't) or `inconclusive`. |
| `report_summary` | What was reported, in at most 500 bytes.                                    |
| `review_summary` | Why the agent decided as it did, in at most 500 bytes.                      |
| `attempt_id`     | The [attempt](reports.md#attempts-and-failures) that produced it, whose MCP tool calls led to the verdict. |
| `extra`          | The extra fields, when the report's setup asks for them.                    |

`GET /reviews/{id}` returns one review, and `GET /reviews` lists them, filtered by `report_id` if you like. Lists take `limit` (1 to 100, default 20) and `offset`, and answer `total_count` and `items`.

## Extra fields

A verdict is often not enough: your platform may want a severity on its own scale, a category, or the words that broke a rule. Describe those fields in an `extra_review_schema`, on a profile or in a report's configuration, and each review returns them in `extra`:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "action": {
      "type": "string",
      "enum": ["none", "warn", "remove", "remove_and_suspend"],
      "description": "What the platform should do with the content"
    },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

```json
"extra": { "severity": "high", "action": "remove_and_suspend", "swears": [] }
```

The schema is a subset of JSON Schema:

- `type`: `object`, `array`, `string`, `number`, `integer` or `boolean`;
- `description`, which the model reads, so use it to say what a field means;
- `properties` for objects, `items` for arrays;
- `enum`, `minimum` / `maximum` and `minLength` / `maxLength`.

It nests at most 5 levels deep and holds at most 100 properties in all. **Every property is required**: the model always fills them all, since some providers refuse optional fields, so there is no `required` keyword. When a field may not apply, say in its `description` what the model should return then, such as an empty string or list. An answer that doesn't match the schema fails the attempt.
