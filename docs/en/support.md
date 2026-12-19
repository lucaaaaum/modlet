---
title: Support and bugs
description: Where to ask for help, report a bug or suggest a feature.
---

Everything goes through [modlet's GitHub issues](https://github.com/lucaaaaum/modlet/issues): questions, bugs and ideas alike. Someone else may have hit the same thing, so search the [open and closed issues](https://github.com/lucaaaaum/modlet/issues?q=is%3Aissue) first; if nothing matches, [open a new one](https://github.com/lucaaaaum/modlet/issues/new).

## Asking for help

If something in these pages is unclear, or modlet doesn't do what you expected, open an issue and say what you are trying to do, what you did and what happened. A question that the documentation should have answered is a documentation bug, and it gets fixed too.

## Reporting a bug

A bug that can be reproduced gets fixed. Include:

- **The version**: the output of `modlet version`, or the release you downloaded.
- **How it runs**: the binary, the NixOS module or a build from source, and the PostgreSQL version.
- **What you did**: the request, with its body, or the steps that lead to the problem.
- **What happened**, and what you expected instead.
- **What modlet said**: the response, the lines of its log around the problem, and, for a moderation that went wrong, the report's attempts (`GET /reports/{id}/attempts/{attemptId}`), whose `error` and `mcp_tool_calls` usually tell why.

**Never post secrets.** Remove API keys, tokens (`modlet_…`), webhook secrets (`whsec_…`) and database passwords from everything you paste, and replace personal data in report payloads with made-up values.

## Suggesting a feature

Open an issue describing the problem you want solved, not only the solution: what your platform needs, and why what modlet does today isn't enough. The [roadmap](https://github.com/lucaaaaum/modlet/blob/main/ROADMAP.md) lists what is already planned.

## Security vulnerabilities

Don't describe a vulnerability in a public issue, where anyone can read it before it is fixed. [Report it privately](https://github.com/lucaaaaum/modlet/security/advisories/new) instead, from the **Report a vulnerability** button in the repository's [Security tab](https://github.com/lucaaaaum/modlet/security): only the maintainers see it, and you can follow the fix there.
