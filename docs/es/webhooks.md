---
title: Webhooks
description: Recibe un aviso cuando un reporte se revisa o falla, y comprueba que fue modlet.
---

En lugar de consultar periódicamente, registra un endpoint de tu plataforma como webhook, y modlet le hará un POST cuando un reporte se revise o falle.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

La `url` debe usar `https`, o `http` en la máquina local. La respuesta trae el `secret` del webhook, que firma cada entrega. Solo se muestra entonces, así que guárdalo.

Después, añade el Id del webhook a los `webhooks` de un perfil o de un reporte. Solo los webhooks de la configuración de un reporte se enteran de él.

## Eventos

| Evento            | Cuándo                                   | `data`                |
| ----------------- | ---------------------------------------- | --------------------- |
| `report.reviewed` | El agente llegó a un veredicto.          | `report` y `review`   |
| `report.failed`   | La moderación se rindió con el reporte.  | `report`              |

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

`report` y `review` tienen la misma forma que en la API.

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

## Cambiar un webhook

- `PATCH /webhooks/{id}` cambia `url`, `description` y `status`. Un webhook `inactive` no recibe nada, ni siquiera eventos de reportes registrados mientras estaba activo.
- `POST /webhooks/{id}/rotate-secret` emite un secreto nuevo y lo devuelve. El antiguo deja de firmar al instante, reintentos incluidos, así que actualiza tu plataforma justo después.
