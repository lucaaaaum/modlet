---
title: Webhooks
description: Seja avisado do que acontece com os reports, e confirme que foi o modlet.
---

Em vez de consultar de tempos em tempos, registre um endpoint da sua plataforma como webhook, e o modlet faz um POST nele quando algo acontece com um report: ele é registrado, revisado, falha, e mais.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

A `url` tem que usar `https`, ou `http` na máquina local. A resposta traz o `secret` do webhook, que assina cada entrega. Ele só aparece nesse momento, então guarde-o.

Depois, adicione o Id do webhook aos `webhooks` de um perfil ou de um report, e ele fica sabendo desses reports. Ou crie-o com `"global": true` para saber de todos os reports, como faria um painel. Um webhook global não pode ser adicionado a um perfil nem a um report, e os perfis aos quais ele foi adicionado antes de virar global continuam com ele, sem que nada chegue duas vezes.

## Eventos

| Evento | Quando | `data` |
| --- | --- | --- |
| `report.registered` | O report foi registrado. | `report` |
| `report.reviewed` | O agente chegou a um veredito. | `report` e `review` |
| `report.failed` | A moderação desistiu do report. | `report` |
| `report.canceled` | O report foi cancelado. | `report` |
| `report.reprocessed` | O report voltou para `pending`. | `report` |
| `attempt.finished` | Uma tentativa terminou, com sucesso ou falha. | `report` e `attempt` |
| `tool_call.finished` | O agente chamou uma ferramenta MCP. Avisado quando a tentativa termina, antes do `attempt.finished`. | `report`, `attempt` e `tool_call` |

Um webhook recebe `report.reviewed` e `report.failed`, a menos que escolha os seus `events` ao ser criado ou alterado, como `"events": ["attempt.finished", "tool_call.finished"]`.

```json
{
  "type": "report.reviewed",
  "timestamp": "2026-12-19T18:32:04Z",
  "data": {
    "report": { "id": "019f3b01-…", "status": "reviewed", "payload": { … }, … },
    "review": { "status": "positive", "extra": { "action": "remove_and_suspend" }, … }
  }
}
```

`report`, `review`, `attempt` e `tool_call` têm os mesmos formatos que na API.

## Verificando uma entrega

As entregas seguem o [Standard Webhooks](https://www.standardwebhooks.com), então as bibliotecas dele as verificam na maioria das linguagens. Cada uma traz três headers:

| Header              | Valor                                                                        |
| ------------------- | ---------------------------------------------------------------------------- |
| `webhook-id`        | O Id do evento, o mesmo em toda nova tentativa: use-o para ignorar duplicatas. |
| `webhook-timestamp` | Quando foi enviada, em segundos Unix: recuse as antigas para impedir replays. |
| `webhook-signature` | `v1,` e um HMAC-SHA256, em base64, de `{id}.{timestamp}.{body}`.             |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

Verifique o corpo bruto, antes de interpretá-lo: a assinatura cobre exatamente os bytes que o modlet enviou.

## Novas tentativas

Responda com qualquer `2xx` para aceitar uma entrega. Qualquer outra coisa, um timeout (15 segundos) ou um redirecionamento, que o modlet não segue, a faz falhar, e ela é tentada de novo com um intervalo crescente. Cada webhook recebe a sua própria entrega, então um endpoint fora do ar não atrasa nenhum outro.

## Histórico de entregas

O modlet registra cada entrega e cada tentativa de enviá-la, para você conferir se um evento chegou à sua plataforma.

- `GET /webhooks/{id}/deliveries` lista as entregas de um webhook, das mais novas para as mais antigas. Filtre-as com `status` e `report_id`.
- `GET /webhooks/{id}/deliveries/{deliveryId}` acrescenta o `body` exatamente como foi enviado e as `attempts`, cada uma com o `response_status` que o seu endpoint respondeu (ausente quando nada voltou, como num timeout) e, quando falhou, o `error`.

O `status` de uma entrega é um destes:

| Status      | Significado                                              |
| ----------- | -------------------------------------------------------- |
| `pending`   | Ainda não entregue; o modlet continua tentando.          |
| `succeeded` | O seu endpoint a aceitou.                                |
| `failed`    | O modlet desistiu depois da última tentativa.            |
| `skipped`   | O webhook estava `inactive` quando chegou a vez dela.    |

## Alterando um webhook

- `PATCH /webhooks/{id}` altera a `url`, a `description`, o `status`, o `global` e os `events`; um `events` vazio traz de volta os dois padrões. Um webhook `inactive` não recebe nada, nem eventos de reports registrados enquanto ele estava ativo.
- `POST /webhooks/{id}/rotate-secret` emite um novo segredo e o devolve. O antigo para de assinar na hora, inclusive nas novas tentativas, então atualize a sua plataforma logo em seguida.
