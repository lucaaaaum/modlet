---
title: Primeiros passos
description: Rode o modlet, emita um token e modere um primeiro report.
---

Esta página roda o modlet na sua máquina e modera um report do começo ao fim.

## 1. Obtenha o binário

Baixe o binário do seu sistema da [última release](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` ou `aarch64-linux`), ou compile a partir do código:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

No NixOS, use o módulo; veja [Configuração](configuration.md#no-nixos).

## 2. Inicie

O modlet precisa de um banco PostgreSQL. Ele cria e migra o próprio schema ao iniciar.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

A `MODLET_ENCRYPTION_KEY` criptografa as chaves de API dos providers no banco. Gere-a uma vez, com `openssl rand -base64 32`, e guarde-a: chaves criptografadas com ela não podem ser lidas com outra.

A API escuta na porta `8080`. `GET /ping` não precisa de token e diz se ela está no ar. [Configuração](configuration.md) lista as outras opções.

## 3. Emita um token

Todas as outras requisições precisam de um token da API. A API não consegue emitir o primeiro sem um token, então o próprio binário o emite direto no banco:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Ele mostra o token uma única vez. Guarde-o: o modlet só mantém o hash. Ele pertence ao grupo `administrator`, que pode fazer tudo; dê às suas plataformas tokens de [grupos](authentication.md#grupos-de-permissão) mais restritos.

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. Registre um provedor

Um provedor é uma conta numa API de LLM. O `name` dele é o prefixo dos modelos que você escolhe depois.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

Veja [Provedores](providers.md) para os outros tipos, incluindo o Ollama e qualquer servidor compatível com a OpenAI.

## 5. Registre um report

Um report leva o conteúdo denunciado em `payload`, em qualquer formato, e a configuração que o modera. Aqui a configuração vai inline, e pede ao agente que explique o veredito numa `explanation`; para algo que você registra mais de uma vez, crie um [perfil](profiles.md) e envie o Id dele.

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
          "explanation": { "type": "string", "description": "Por que você chegou ao veredito, em uma ou duas frases" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "Ninguém te quer aqui. Sai e não volta nunca mais."
    }
  }'
```

A resposta é o report, `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. Leia o veredito

Quando o agente termina, o report fica `reviewed`, e a review dele traz o veredito:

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
        "explanation": "O comentário ataca um usuário com hostilidade e nada mais, o que é assédio."
      },
      …
    }
  ]
}
```

O veredito sempre vem; a `explanation` vem porque o report a pediu. Qualquer campo de que a sua plataforma precise pode ser pedido do mesmo jeito; veja [Reviews](reviews.md#campos-extras).

Consultar de tempos em tempos funciona, mas uma plataforma geralmente prefere ser avisada: registre um [webhook](webhooks.md) e adicione-o aos `webhooks` do report.
