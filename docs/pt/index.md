---
title: Introdução
description: O que é o modlet e como um report vira um veredito.
---

Do sufixo *-let* do inglês médio, um *modlet* é um pequeno moderador. É uma API HTTP que modera conteúdo com um agente LLM, então qualquer plataforma que consiga fazer uma chamada HTTPS pode usá-lo.

## Como funciona

1. A sua plataforma registra um **report** com `POST /reports`: o conteúdo denunciado, no formato JSON em que a plataforma já o guarda, e a configuração que o modera.
2. O modlet responde `201 Created` na hora, com o report `pending`, e coloca a moderação na fila.
3. Um agente LLM lê o report. Se você registrou **servidores MCP**, ele pode chamar as ferramentas deles para buscar contexto, como o histórico do usuário ou o anúncio denunciado.
4. O modlet guarda o veredito do agente como uma **review** e avisa a sua plataforma por um **webhook** assinado, ou a plataforma o lê com `GET /reports/{id}` e `GET /reviews`.

Uma review diz se o report está certo:

| Veredito       | Significado                                                      |
| -------------- | ---------------------------------------------------------------- |
| `positive`     | O report está correto: o conteúdo viola as regras.               |
| `negative`     | O report não está correto: o conteúdo está ok.                   |
| `inconclusive` | O agente não conseguiu decidir, mesmo consultando as ferramentas. |

O que a sua plataforma faz com o veredito (remover um post, suspender uma conta, encaminhar para uma pessoa) é com ela. O modlet só modera.

## As peças

| Recurso         | O que guarda                                          | Página                                 |
| --------------- | ----------------------------------------------------- | -------------------------------------- |
| `/ai/providers` | Contas em APIs de LLM e as suas chaves                | [Provedores](providers.md)             |
| `/ai/profiles`  | Configurações de moderação com nome                   | [Perfis](profiles.md)                  |
| `/ai/mcp`       | Servidores MCP que o agente pode consultar            | [Servidores MCP](mcp-servers.md)       |
| `/reports`      | Reports a moderar, e as tentativas de moderá-los      | [Reports](reports.md)                  |
| `/reviews`      | Os vereditos                                          | [Reviews](reviews.md)                  |
| `/webhooks`     | Endpoints avisados quando um report é revisado ou falha | [Webhooks](webhooks.md)              |
| `/tokens`       | Tokens da API                                         | [Autenticação](authentication.md)      |
| `/groups`       | Grupos de permissão dos tokens | [Autenticação](authentication.md#grupos-de-permissão) |

Comece pelos [Primeiros passos](getting-started.md), que rodam o modlet e moderam um primeiro report. Enquanto a API roda, a referência completa fica em `/docs`, e a especificação OpenAPI em `/openapi.json` (ou `/openapi.yaml`).

Travou, ou achou um bug? Veja [Suporte e bugs](support.md).
