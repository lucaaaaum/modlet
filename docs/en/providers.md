---
title: Providers
description: Accounts on LLM APIs, and how models are named after them.
---

A provider is one account on an LLM API. Models are always named after the provider they run on, as `provider/model`: with a provider named `openai`, `openai/gpt-5`.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

| Field         | Description                                                                                           |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| `name`        | Unique, and can't change later. Lowercase letters, digits, `-` and `_`: no slash, since it prefixes model names. |
| `kind`        | The API it speaks; see below. Can't change later.                                                     |
| `base_url`    | The endpoint, when it isn't the default one.                                                          |
| `api_key`     | The account's key. Write-only: modlet never returns it, only `has_api_key`. Stored encrypted with `MODLET_ENCRYPTION_KEY`. |
| `description` | Free text.                                                                                            |

## Kinds

| Kind            | `api_key`  | `base_url`                                         |
| --------------- | ---------- | -------------------------------------------------- |
| `openai`        | Required   | Optional                                           |
| `anthropic`     | Required   | Optional                                           |
| `google`        | Required   | Optional                                           |
| `openrouter`    | Required   | Optional                                           |
| `ollama`        | Optional   | The server root; defaults to `http://localhost:11434` |
| `openai_compat` | Optional   | Required: any server speaking the OpenAI API       |

The model is the provider's own identifier, after the first slash, so it may hold slashes itself: `openrouter/anthropic/claude-sonnet-5-5`.

## Effort

Profiles and reports may ask for a reasoning effort: `none`, `minimal`, `low`, `medium`, `high`, `xhigh` or `max`. A provider that lacks a level gets the closest one it has; for example, Anthropic has no `none` or `minimal`, so both become `low`. Leave it out for the provider's default.

## Changing a provider

`PATCH /ai/providers/{id}` changes the `description`, `base_url` (an empty string restores the default), `api_key` and `status`. A provider is never deleted, since the reports moderated with it keep pointing at it: set its `status` to `inactive` instead, and moderations that need it fail at once rather than being retried.
