---
title: Webhooks
description: Seja avisado quando um report é revisado ou falha, e confirme que foi o modlet.
---

Em vez de consultar de tempos em tempos, registre um endpoint da sua plataforma como webhook, e o modlet faz um POST nele quando um report é revisado ou falha.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

A `url` tem que usar `https`, ou `http` na máquina local. A resposta traz o `secret` do webhook, que assina cada entrega. Ele só aparece nesse momento, então guarde-o.

Depois, adicione o Id do webhook aos `webhooks` de um perfil ou de um report. Só os webhooks da configuração de um report ficam sabendo dele.

## Eventos

| Evento            | Quando                                   | `data`                |
| ----------------- | ---------------------------------------- | --------------------- |
| `report.reviewed` | O agente chegou a um veredito.           | `report` e `review`   |
| `report.failed`   | A moderação desistiu do report.          | `report`              |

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

`report` e `review` têm o mesmo formato que na API.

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

## Alterando um webhook

- `PATCH /webhooks/{id}` altera `url`, `description` e `status`. Um webhook `inactive` não recebe nada, nem eventos de reports registrados enquanto ele estava ativo.
- `POST /webhooks/{id}/rotate-secret` emite um novo segredo e o devolve. O antigo para de assinar na hora, inclusive nas novas tentativas, então atualize a sua plataforma logo em seguida.
