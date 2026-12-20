---
title: Profiles
description: Named moderation setups that reports are registered with.
---

A profile is a named moderation setup: the model, how it reasons, what it is told, which tools it may use and who hears about the verdict. Register reports with its Id instead of repeating the setup on each one.

```sh
curl http://localhost:8080/ai/profiles \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "marketplace-listings",
    "model": "openai/gpt-5",
    "effort": "medium",
    "system_prompt": "You moderate listings on a second-hand marketplace. …",
    "mcp_servers": ["019f3a1c-…"],
    "webhooks": ["019f3a2d-…"]
  }'
```

| Field                    | Description                                                                                         |
| ------------------------ | --------------------------------------------------------------------------------------------------- |
| `name`                   | Unique; lowercase letters, digits, `-` and `_`.                                                     |
| `model`                  | `provider/model`; see [Providers](providers.md).                                                    |
| `effort`                 | `none` … `max`; leave it out for the provider's default.                                           |
| `system_prompt`          | What the model is told before the report. Leave it out for the server's [default system prompt](configuration.md#changing-settings-through-the-api). |
| `prompt_injection_guard` | `true` or `false`; leave it out to follow the server's [settings](configuration.md#changing-settings-through-the-api). See [Reports](reports.md#the-prompt-injection-guard). |
| `max_steps`              | Most model calls the agent makes in one moderation, from 1 to 50. Defaults to 10.                   |
| `mcp_servers`            | Ids of the [MCP servers](mcp-servers.md) the agent may consult.                                     |
| `webhooks`               | Ids of the [webhooks](webhooks.md) told when a report is reviewed or fails.                         |
| `extra_review_schema`    | Extra fields every review carries; see [Reviews](reviews.md#extra-fields).                          |
| `description`            | Free text.                                                                                          |

## Profiles don't change

Everything but `description` and `status` is fixed once the profile exists, so a profile always describes the reports moderated with it. To change the setup, create a new profile, and set the old one's `status` to `inactive` with `PATCH /ai/profiles/{id}`: inactive profiles can't be used for new reports.

A report can still change any field of its profile for itself; see [Reports](reports.md#the-setup).
