---
title: Reviews
description: The verdict, and the extra fields your platform asks for.
---

A review is the agent's verdict on a report. A report has one for each successful moderation: usually one, more when it was [reprocessed](reports.md#reprocessing).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "extra": {
    "report_summary": "A listing selling a sealed iPhone 17 Pro for R$ 900.",
    "review_summary": "The price is a fraction of the market's, and the seller's account is two days old with three listings taken down for the same pattern."
  },
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Field        | Description                                                                 |
| ------------ | --------------------------------------------------------------------------- |
| `status`     | `positive` (the report is correct), `negative` (it isn't) or `inconclusive`. |
| `extra`      | The [extra fields](#extra-fields), when the report's setup asks for them.   |
| `attempt_id` | The [attempt](reports.md#attempts-and-failures) that produced it, whose MCP tool calls led to the verdict. |

`GET /reviews/{id}` returns one review, and `GET /reviews` lists them, filtered by `report_id` if you like. Lists take `limit` (1 to 100, default 20) and `offset`, and answer `total_count` and `items`.

## Extra fields

On its own, a review is just the verdict. Anything else you want to know about the report, you ask for: describe the fields in an `extra_review_schema`, on a profile or in a report's configuration, and each review returns them in `extra`. You only pay for the fields you ask for.

### Summaries

The most common ask is to know what happened: what was reported, and why the agent decided as it did. Two text fields are enough, and they are what the review above carries:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "report_summary": {
      "type": "string",
      "description": "What was reported, in one or two sentences"
    },
    "review_summary": {
      "type": "string",
      "description": "Why you reached the verdict, citing what the tools told you"
    }
  }
}
```

Name them as you like, and use the `description` to say how long they should be, which language to write them in, or what to mention. Ask for a length there rather than with `maxLength`: a model doesn't count characters well, and an answer over a `maxLength` fails the attempt.

### Your platform's own fields

A verdict is often not enough to act on: your platform may want a severity on its own scale, a category, or the words that broke a rule. Ask for them the same way, next to the summaries or instead of them:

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

### The schema

The schema is a subset of JSON Schema:

- `type`: `object`, `array`, `string`, `number`, `integer` or `boolean`;
- `description`, which the model reads, so use it to say what a field means;
- `properties` for objects, `items` for arrays;
- `enum`, `minimum` / `maximum` and `minLength` / `maxLength`.

It nests at most 5 levels deep and holds at most 100 properties in all. **Every property is required**: the model always fills them all, since some providers refuse optional fields, so there is no `required` keyword. When a field may not apply, say in its `description` what the model should return then, such as an empty string or list. An answer that doesn't match the schema fails the attempt.
