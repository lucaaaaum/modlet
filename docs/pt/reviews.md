---
title: Reviews
description: O veredito e os campos extras que a sua plataforma pede.
---

Uma review é o veredito do agente sobre um report. Um report tem uma para cada moderação bem-sucedida: geralmente uma, mais quando foi [reprocessado](reports.md#reprocessamento).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "extra": {
    "report_summary": "Um anúncio vendendo um iPhone 17 Pro lacrado por R$ 900.",
    "review_summary": "O preço é uma fração do de mercado, e a conta do vendedor tem dois dias, com três anúncios removidos pelo mesmo padrão."
  },
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Campo        | Descrição                                                                   |
| ------------ | --------------------------------------------------------------------------- |
| `status`     | `positive` (o report está correto), `negative` (não está) ou `inconclusive`. |
| `extra`      | Os [campos extras](#campos-extras), quando a configuração do report os pede. |
| `attempt_id` | A [tentativa](reports.md#tentativas-e-falhas) que a produziu, cujas chamadas a ferramentas MCP levaram ao veredito. |

`GET /reviews/{id}` devolve uma review, e `GET /reviews` as lista, filtradas por `report_id` se você quiser. Listas aceitam `limit` (de 1 a 100, padrão 20) e `offset`, e respondem `total_count` e `items`.

## Campos extras

Sozinha, uma review é só o veredito. Qualquer outra coisa que você queira saber sobre o report, você pede: descreva os campos num `extra_review_schema`, num perfil ou na configuração de um report, e cada review os devolve em `extra`. Você só paga pelos campos que pede.

### Resumos

O pedido mais comum é saber o que aconteceu: o que foi denunciado, e por que o agente decidiu como decidiu. Dois campos de texto bastam, e são eles que a review acima traz:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "report_summary": {
      "type": "string",
      "description": "O que foi denunciado, em uma ou duas frases"
    },
    "review_summary": {
      "type": "string",
      "description": "Por que você chegou ao veredito, citando o que as ferramentas disseram"
    }
  }
}
```

Dê a eles o nome que quiser, e use a `description` para dizer o tamanho que devem ter, em que língua escrevê-los ou o que mencionar. Peça o tamanho ali, e não com `maxLength`: um modelo não conta caracteres bem, e uma resposta acima de um `maxLength` faz a tentativa falhar.

### Os campos da sua plataforma

Muitas vezes um veredito não basta para agir: a sua plataforma pode querer uma gravidade na escala dela, uma categoria, ou as palavras que quebraram uma regra. Peça-os do mesmo jeito, junto com os resumos ou no lugar deles:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "action": {
      "type": "string",
      "enum": ["none", "warn", "remove", "remove_and_suspend"],
      "description": "O que a plataforma deve fazer com o conteúdo"
    },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

```json
"extra": { "severity": "high", "action": "remove_and_suspend", "swears": [] }
```

### O schema

O schema é um subconjunto do JSON Schema:

- `type`: `object`, `array`, `string`, `number`, `integer` ou `boolean`;
- `description`, que o modelo lê, então use-a para dizer o que um campo significa;
- `properties` para objetos, `items` para arrays;
- `enum`, `minimum` / `maximum` e `minLength` / `maxLength`.

Ele aninha no máximo 5 níveis e tem no máximo 100 propriedades no total. **Toda propriedade é obrigatória**: o modelo sempre preenche todas, já que alguns provedores recusam campos opcionais, então não existe a palavra-chave `required`. Quando um campo pode não se aplicar, diga na `description` o que o modelo deve devolver nesse caso, como uma string ou lista vazia. Uma resposta que não segue o schema faz a tentativa falhar.
