---
title: Introduction
description: What modlet is and how a report becomes a verdict.
---

From the Middle English suffix *-let*, a *modlet* is a small moderator. It is an HTTP API that moderates content with an LLM agent, so any platform that can make an HTTPS call can use it.

## How it works

1. Your platform registers a **report** with `POST /reports`: the reported content, in whatever JSON shape the platform already stores it, and the setup that moderates it.
2. modlet answers `201 Created` at once, with the report `pending`, and queues its moderation.
3. An LLM agent reads the report. When you registered **MCP servers**, it may call their tools to look up context, such as the user's history or the listing that was reported.
4. modlet stores the agent's verdict as a **review** and tells your platform through a signed **webhook**, or your platform reads it with `GET /reports/{id}` and `GET /reviews`.

A review says whether the report is right:

| Verdict        | Meaning                                                          |
| -------------- | ---------------------------------------------------------------- |
| `positive`     | The report is correct: the content breaks the rules.             |
| `negative`     | The report is not correct: the content is fine.                  |
| `inconclusive` | The agent could not decide, even after consulting its tools.     |

What your platform does with the verdict (removing a post, suspending an account, sending it to a human) is its own business. modlet only moderates.

## The pieces

| Resource        | What it holds                                       | Page                                   |
| --------------- | --------------------------------------------------- | -------------------------------------- |
| `/ai/providers` | Accounts on LLM APIs and their keys                 | [Providers](providers.md)              |
| `/ai/profiles`  | Named moderation setups                             | [Profiles](profiles.md)                |
| `/ai/mcp`       | MCP servers the agent may consult                   | [MCP servers](mcp-servers.md)          |
| `/reports`      | Reports to moderate, and the attempts to moderate them | [Reports](reports.md)               |
| `/reviews`      | The verdicts                                        | [Reviews](reviews.md)                  |
| `/webhooks`     | Endpoints told when a report is reviewed or fails   | [Webhooks](webhooks.md)                |
| `/tokens`       | API tokens                                          | [Authentication](authentication.md)    |
| `/groups`       | Permission groups of the tokens                     | [Authentication](authentication.md#permission-groups) |

Start with [Getting started](getting-started.md), which runs modlet and moderates a first report. While the API runs, its full reference lives at `/docs`, and the OpenAPI spec at `/openapi.json` (or `/openapi.yaml`).

Stuck, or found a bug? See [Support and bugs](support.md).
