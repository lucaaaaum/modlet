---
title: Provedores
description: Contas em APIs de LLM, e como os modelos recebem o nome delas.
---

Um provedor é uma conta numa API de LLM. Os modelos sempre levam o nome do provedor em que rodam, como `provider/model`: com um provedor chamado `openai`, `openai/gpt-5`.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

| Campo         | Descrição                                                                                             |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| `name`        | Único, e não muda depois. Letras minúsculas, dígitos, `-` e `_`: sem barra, já que é o prefixo dos nomes de modelo. |
| `kind`        | A API que ele fala; veja abaixo. Não muda depois.                                                     |
| `base_url`    | O endpoint, quando não é o padrão.                                                                    |
| `api_key`     | A chave da conta. Só de escrita: o modlet nunca a devolve, só `has_api_key`. Guardada criptografada com a `MODLET_ENCRYPTION_KEY`. |
| `description` | Texto livre.                                                                                          |

## Tipos

| Tipo            | `api_key`    | `base_url`                                              |
| --------------- | ------------ | ------------------------------------------------------- |
| `openai`        | Obrigatória  | Opcional                                                |
| `anthropic`     | Obrigatória  | Opcional                                                |
| `google`        | Obrigatória  | Opcional                                                |
| `openrouter`    | Obrigatória  | Opcional                                                |
| `ollama`        | Opcional     | A raiz do servidor; padrão `http://localhost:11434`     |
| `openai_compat` | Opcional     | Obrigatória: qualquer servidor que fale a API da OpenAI |

O modelo é o identificador do próprio provedor, depois da primeira barra, então ele pode ter barras: `openrouter/anthropic/claude-sonnet-5-5`.

## Esforço

Perfis e reports podem pedir um nível de raciocínio (`effort`): `none`, `minimal`, `low`, `medium`, `high`, `xhigh` ou `max`. Um provedor que não tem um nível recebe o mais próximo que tiver; por exemplo, a Anthropic não tem `none` nem `minimal`, então os dois viram `low`. Deixe de fora para usar o padrão do provedor.

## Alterando um provedor

`PATCH /ai/providers/{id}` altera `description`, `base_url` (uma string vazia volta ao padrão), `api_key` e `status`. Um provedor nunca é apagado, já que os reports moderados com ele continuam apontando para ele: mude o `status` para `inactive`, e as moderações que precisam dele falham na hora em vez de serem tentadas de novo.
