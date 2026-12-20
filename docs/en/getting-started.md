---
title: Getting started
description: Run modlet, issue a token and moderate a first report.
---

This page runs modlet on your machine and moderates one report from start to finish.

## 1. Get the binary

Download the binary for your system from the [latest release](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` or `aarch64-linux`), or build it from source:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

On NixOS, use the module instead; see [Configuration](configuration.md#on-nixos).

## 2. Start it

modlet needs a PostgreSQL database. It creates and migrates its schema by itself at boot.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` encrypts the providers' API keys in the database. Generate it once, with `openssl rand -base64 32`, and keep it: keys encrypted with it can't be read with another.

The API listens on port `8080`. `GET /ping` needs no token and tells you it is up. [Configuration](configuration.md) lists the other settings.

## 3. Issue a token

Every other request needs an API token. The API can't issue the first one without a token, so the binary issues it straight into the database:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

It prints the token once. Store it: modlet keeps only its hash. It belongs to the `administrator` group, which may do everything; give your platforms tokens of narrower [groups](authentication.md#permission-groups).

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. Register a provider

A provider is an account on an LLM API. Its `name` prefixes the models you pick later.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

See [Providers](providers.md) for the other kinds, including Ollama and any OpenAI-compatible server.

## 5. Register a report

A report carries the reported content in `payload`, in any shape, and the setup that moderates it. Here the setup is given inline, and asks the agent to explain its verdict in an `explanation`; for anything you register more than once, create a [profile](profiles.md) and send its Id instead.

```sh
curl http://localhost:8080/reports \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "configuration": {
      "model": "openai/gpt-5",
      "extra_review_schema": {
        "type": "object",
        "properties": {
          "explanation": { "type": "string", "description": "Why you reached the verdict, in one or two sentences" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "Nobody wants you here. Log off and never come back."
    }
  }'
```

The answer is the report, `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. Read the verdict

When the agent is done, the report is `reviewed`, and its review holds the verdict:

```sh
curl "http://localhost:8080/reviews?report_id=019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04" \
  -H "Authorization: Bearer $MODLET_TOKEN"
```

```json
{
  "total_count": 1,
  "items": [
    {
      "status": "positive",
      "extra": {
        "explanation": "The comment targets a user with hostility and no other content, which is harassment."
      },
      …
    }
  ]
}
```

The verdict is always there; `explanation` is there because the report asked for it. Any field your platform needs can be asked for the same way; see [Reviews](reviews.md#extra-fields).

Polling works, but a platform usually wants to be told: register a [webhook](webhooks.md) and add it to the report's `webhooks`.
