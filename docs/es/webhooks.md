---
title: Webhooks
description: Recibe avisos de lo que les pasa a los reportes, y verifica que fue modlet.
---

En lugar de consultar periódicamente, registra un endpoint de tu plataforma como webhook, y modlet le hace un POST cuando algo le pasa a un reporte: se registra, se revisa, falla, y más.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

La `url` debe usar `https`, o `http` en la máquina local. La respuesta trae el `secret` del webhook, que firma cada entrega. Solo se muestra entonces, así que guárdalo.

Luego añade el Id del webhook a los `webhooks` de un perfil o de un reporte, y se entera de esos reportes. O créalo con `"global": true` para enterarse de todos los reportes, como haría un panel. Un webhook global no se puede añadir a un perfil ni a un reporte, y los perfiles a los que se añadió antes de volverse global lo conservan, sin que nada le llegue dos veces.

## Eventos

| Evento | Cuándo | `data` |
| --- | --- | --- |
| `report.registered` | Se registró el reporte. | `report` |
| `report.reviewed` | El agente llegó a un veredicto. | `report` y `review` |
| `report.failed` | La moderación se rindió con el reporte. | `report` |
| `report.canceled` | Se canceló el reporte. | `report` |
| `report.reprocessed` | El reporte volvió a `pending`. | `report` |
| `attempt.finished` | Terminó un intento, con éxito o con fallo. | `report` y `attempt` |
| `tool_call.finished` | El agente llamó a una herramienta MCP. Se avisa cuando termina su intento, antes de `attempt.finished`. | `report`, `attempt` y `tool_call` |

Un webhook recibe `report.reviewed` y `report.failed`, salvo que elija sus `events` al crearse o modificarse, como `"events": ["attempt.finished", "tool_call.finished"]`.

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

`report`, `review`, `attempt` y `tool_call` tienen las mismas formas que en la API.

## Verificar una entrega

Las entregas siguen [Standard Webhooks](https://www.standardwebhooks.com), así que sus bibliotecas las verifican en la mayoría de los lenguajes. Cada una lleva tres cabeceras:

| Cabecera            | Valor                                                                          |
| ------------------- | ------------------------------------------------------------------------------ |
| `webhook-id`        | El Id del evento, el mismo en cada reintento: úsalo para ignorar duplicados.   |
| `webhook-timestamp` | Cuándo se envió, en segundos Unix: rechaza los antiguos para evitar repeticiones. |
| `webhook-signature` | `v1,` y un HMAC-SHA256, en base64, de `{id}.{timestamp}.{body}`.               |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

Verifica el cuerpo en bruto, antes de interpretarlo: la firma cubre exactamente los bytes que envió modlet.

## Reintentos

Responde con cualquier `2xx` para aceptar una entrega. Cualquier otra cosa, un tiempo de espera agotado (15 segundos) o una redirección, que modlet no sigue, la hace fallar, y se reintenta con una espera creciente. Cada webhook recibe su propia entrega, así que un endpoint caído no retrasa a ningún otro.

## Historial de entregas

modlet registra cada entrega y cada intento de enviarla, para que compruebes si un evento llegó a tu plataforma.

- `GET /webhooks/{id}/deliveries` lista las entregas de un webhook, de la más reciente a la más antigua. Fíltralas con `status` y `report_id`.
- `GET /webhooks/{id}/deliveries/{deliveryId}` añade el `body` exactamente como se envió y sus `attempts`, cada uno con el `response_status` que respondió tu endpoint (ausente cuando no volvió nada, como en un tiempo de espera agotado) y, si falló, el `error`.

El `status` de una entrega es uno de estos:

| Estado      | Significado                                              |
| ----------- | -------------------------------------------------------- |
| `pending`   | Aún no entregada; modlet sigue intentándolo.             |
| `succeeded` | Tu endpoint la aceptó.                                   |
| `failed`    | modlet se rindió tras su último reintento.               |
| `skipped`   | El webhook estaba `inactive` cuando le llegó el turno.   |

## Cambiar un webhook

- `PATCH /webhooks/{id}` cambia la `url`, la `description`, el `status`, `global` y `events`; un `events` vacío devuelve los dos por defecto. Un webhook `inactive` no recibe nada, ni siquiera eventos de reportes registrados mientras estaba activo.
- `POST /webhooks/{id}/rotate-secret` emite un secreto nuevo y lo devuelve. El antiguo deja de firmar al instante, reintentos incluidos, así que actualiza tu plataforma justo después.
