---
title: Webhooks
description: اعلم حين يُراجَع بلاغ أو يفشل، وتحقّق من أن المُرسل هو modlet.
---

بدلًا من الاستعلام الدوري، سجّل نقطة نهاية في منصتك بوصفها webhook، وسيرسل إليها modlet طلب POST حين يُراجَع بلاغ أو يفشل.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

يجب أن يستخدم `url` البروتوكول `https`، أو `http` على الجهاز المحلي. يحمل الرد `secret` الخاص بالـ webhook، الذي يوقّع كل تسليم. لا يُعرض إلا في تلك اللحظة، فاحفظه.

ثم أضف معرّف الـ webhook إلى `webhooks` في ملف إعداد أو بلاغ. لا تعلم ببلاغ إلا الـ webhooks الموجودة في إعداده.

## الأحداث

| الحدث             | متى                                      | `data`               |
| ----------------- | ---------------------------------------- | -------------------- |
| `report.reviewed` | توصّل الوكيل إلى حكم.                    | `report` و`review`   |
| `report.failed`   | تخلّى الإشراف عن البلاغ.                 | `report`             |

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

لـ `report` و`review` الشكل نفسه الذي في الواجهة البرمجية.

## التحقق من تسليم

تتبع التسليمات معيار [Standard Webhooks](https://www.standardwebhooks.com)، لذا تتحقق منها مكتباته في معظم اللغات. يحمل كل تسليم ثلاث ترويسات:

| الترويسة            | القيمة                                                                    |
| ------------------- | ------------------------------------------------------------------------- |
| `webhook-id`        | معرّف الحدث، وهو نفسه في كل إعادة: استخدمه لتجاهل التكرارات.              |
| `webhook-timestamp` | وقت الإرسال، بثواني Unix: ارفض القديم منها لمنع إعادة الإرسال الخبيثة.     |
| `webhook-signature` | `v1,` يليها HMAC-SHA256، بترميز base64، للنص `{id}.{timestamp}.{body}`.    |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

تحقّق من الجسم الخام قبل تحليله: التوقيع يغطي البايتات نفسها التي أرسلها modlet بالضبط.

## الإعادة

أجب بأي `2xx` لقبول التسليم. أي شيء آخر، أو انتهاء المهلة (15 ثانية)، أو إعادة توجيه لا يتبعها modlet، يُفشل التسليم، فيُعاد بمهلة متزايدة. لكل webhook تسليمه الخاص، فلا تؤخّر نقطة نهاية متوقفة أي نقطة أخرى.

## تعديل webhook

- يعدّل `PATCH /webhooks/{id}` الحقول `url` و`description` و`status`. لا يتلقى webhook في حالة `inactive` أي شيء، ولا حتى أحداث البلاغات التي سُجّلت حين كان نشطًا.
- يصدر `POST /webhooks/{id}/rotate-secret` سرًّا جديدًا ويعيده. يتوقف القديم عن التوقيع فورًا، بما في ذلك عمليات الإعادة، فحدّث منصتك مباشرة بعد ذلك.
