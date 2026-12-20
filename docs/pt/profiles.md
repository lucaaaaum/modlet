---
title: Perfis
description: Configurações de moderação com nome, usadas no registro de reports.
---

Um perfil é uma configuração de moderação com nome: o modelo, como ele raciocina, o que ele ouve, quais ferramentas pode usar e quem fica sabendo do veredito. Registre reports com o Id dele em vez de repetir a configuração em cada um.

```sh
curl http://localhost:8080/ai/profiles \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "marketplace-listings",
    "model": "openai/gpt-5",
    "effort": "medium",
    "system_prompt": "Você modera anúncios de um marketplace de usados. …",
    "mcp_servers": ["019f3a1c-…"],
    "webhooks": ["019f3a2d-…"]
  }'
```

| Campo                    | Descrição                                                                                           |
| ------------------------ | --------------------------------------------------------------------------------------------------- |
| `name`                   | Único; letras minúsculas, dígitos, `-` e `_`.                                                       |
| `model`                  | `provider/model`; veja [Provedores](providers.md).                                                  |
| `effort`                 | `none` … `max`; deixe de fora para o padrão do provedor.                                           |
| `system_prompt`          | O que o modelo ouve antes do report. Deixe de fora para o [system prompt padrão](configuration.md#alterando-configurações-pela-api) do servidor. |
| `prompt_injection_guard` | `true` ou `false`; deixe de fora para seguir as [configurações](configuration.md#alterando-configurações-pela-api) do servidor. Veja [Reports](reports.md#a-proteção-contra-prompt-injection). |
| `max_steps`              | Máximo de chamadas ao modelo que o agente faz numa moderação, de 1 a 50. Padrão: 10.                |
| `mcp_servers`            | Ids dos [servidores MCP](mcp-servers.md) que o agente pode consultar.                               |
| `webhooks`               | Ids dos [webhooks](webhooks.md) avisados quando um report é revisado ou falha.                      |
| `extra_review_schema`    | Campos extras que toda review traz; veja [Reviews](reviews.md#campos-extras).                       |
| `description`            | Texto livre.                                                                                        |

## Perfis não mudam

Tudo, exceto `description` e `status`, fica fixo depois que o perfil existe, então um perfil sempre descreve os reports moderados com ele. Para mudar a configuração, crie um perfil novo e mude o `status` do antigo para `inactive` com `PATCH /ai/profiles/{id}`: perfis inativos não podem ser usados em reports novos.

Um report ainda pode mudar qualquer campo do seu perfil só para si; veja [Reports](reports.md#a-configuração-de-moderação).
