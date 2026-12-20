---
title: Вебхуки
description: Узнавайте о том, что происходит с жалобами, и проверяйте, что это был modlet.
---

Вместо периодических опросов зарегистрируйте эндпоинт своей платформы как webhook, и modlet будет отправлять на него POST, когда с жалобой что-то происходит: её регистрируют, выносят вердикт, она завершается сбоем и не только.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url` должен использовать `https` или `http` на локальной машине. Ответ содержит `secret` вебхука, которым подписывается каждая доставка. Он показывается только в этот момент, так что сохраните его.

Затем добавьте Id webhook в `webhooks` профиля или жалобы, и он будет узнавать об этих жалобах. Или создайте его с `"global": true`, чтобы узнавать обо всех жалобах, как нужно панели мониторинга. Глобальный webhook нельзя добавить в профиль или жалобу, а профили, в которые его добавили до того, как он стал глобальным, сохраняют его, и ничто не приходит дважды.

## События

| Событие | Когда | `data` |
| --- | --- | --- |
| `report.registered` | Жалоба зарегистрирована. | `report` |
| `report.reviewed` | Агент вынес вердикт. | `report` и `review` |
| `report.failed` | Модерация отказалась от жалобы. | `report` |
| `report.canceled` | Жалоба отменена. | `report` |
| `report.reprocessed` | Жалоба возвращена в `pending`. | `report` |
| `attempt.finished` | Попытка завершилась, успешно или нет. | `report` и `attempt` |
| `tool_call.finished` | Агент вызвал инструмент MCP. Сообщается по завершении попытки, перед `attempt.finished`. | `report`, `attempt` и `tool_call` |

Webhook получает `report.reviewed` и `report.failed`, если при создании или изменении не выберет свои `events`, например `"events": ["attempt.finished", "tool_call.finished"]`.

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

`report`, `review`, `attempt` и `tool_call` имеют ту же структуру, что и в API.

## Проверка доставки

Доставки следуют [Standard Webhooks](https://www.standardwebhooks.com), поэтому их проверяют библиотеки этого стандарта для большинства языков. В каждой три заголовка:

| Заголовок           | Значение                                                                     |
| ------------------- | ---------------------------------------------------------------------------- |
| `webhook-id`        | Id события, одинаковый во всех повторах: по нему отбрасывайте дубликаты.     |
| `webhook-timestamp` | Время отправки в секундах Unix: отклоняйте старые, чтобы не допустить повторного воспроизведения. |
| `webhook-signature` | `v1,` и HMAC-SHA256 в base64 от `{id}.{timestamp}.{body}`.                   |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

Проверяйте исходное тело до разбора: подпись покрывает ровно те байты, что отправил modlet.

## Повторы

Ответьте любым `2xx`, чтобы принять доставку. Любой другой ответ, тайм-аут (15 секунд) или перенаправление, по которому modlet не переходит, проваливает её, и она повторяется с растущей паузой. Каждый вебхук получает собственную доставку, так что недоступный адрес не задерживает остальные.

## Изменение вебхука

- `PATCH /webhooks/{id}` меняет `url`, `description`, `status`, `global` и `events`; пустой `events` возвращает два события по умолчанию. Webhook в статусе `inactive` ничего не получает, даже события жалоб, зарегистрированных, пока он был активен.
- `POST /webhooks/{id}/rotate-secret` выпускает новый секрет и возвращает его. Старый сразу перестаёт подписывать, в том числе повторы, поэтому обновите платформу сразу после этого.
