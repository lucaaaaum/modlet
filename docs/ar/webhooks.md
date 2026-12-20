---
title: Webhooks
description: اعلم بما يحدث للبلاغات، وتحقّق من أن المُرسل هو modlet.
---

بدلًا من الاستعلام الدوري، سجّل نقطة نهاية في منصتك بوصفها webhook، وسيرسل إليها modlet طلب POST حين يحدث شيء لبلاغ: يُسجَّل، يُراجَع، يفشل، وغير ذلك.

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

يجب أن يستخدم `url` البروتوكول `https`، أو `http` على الجهاز المحلي. يحمل الرد `secret` الخاص بالـ webhook، الذي يوقّع كل تسليم. لا يُعرض إلا في تلك اللحظة، فاحفظه.

ثم أضف معرّف الـ webhook إلى `webhooks` لملف إعداد أو بلاغ، فيعلم بتلك البلاغات. أو أنشئه بـ `"global": true` ليعلم بكل البلاغات، كما تحتاج لوحة متابعة. لا يمكن إضافة webhook عام إلى ملف إعداد أو بلاغ، وملفات الإعداد التي أُضيف إليها قبل أن يصبح عامًا تحتفظ به، دون أن يصله شيء مرتين.

## الأحداث

| الحدث | متى | `data` |
| --- | --- | --- |
| `report.registered` | سُجّل البلاغ. | `report` |
| `report.reviewed` | توصّل الوكيل إلى حكم. | `report` و`review` |
| `report.failed` | تخلّى الإشراف عن البلاغ. | `report` |
| `report.canceled` | أُلغي البلاغ. | `report` |
| `report.reprocessed` | أُعيد البلاغ إلى `pending`. | `report` |
| `attempt.finished` | انتهت محاولة، نجحت أو فشلت. | `report` و`attempt` |
| `tool_call.finished` | استدعى الوكيل أداة MCP. يُبلَّغ عنها عند انتهاء محاولتها، قبل `attempt.finished`. | `report`, `attempt` و`tool_call` |

يتلقى الـ webhook الحدثين `report.reviewed` و`report.failed`، ما لم يختر `events` الخاصة به عند إنشائه أو تعديله، مثل `"events": ["attempt.finished", "tool_call.finished"]`.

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

لـ `report` و`review` و`attempt` و`tool_call` الأشكال نفسها التي في الواجهة البرمجية.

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

## سجل التسليمات

يسجّل modlet كل تسليم وكل محاولة لإرساله، لتتحقق مما إذا كان حدث ما قد وصل إلى منصتك.

- `GET /webhooks/{id}/deliveries` يسرد تسليمات webhook، الأحدث أولًا. صفِّها باستخدام `status` و`report_id`.
- `GET /webhooks/{id}/deliveries/{deliveryId}` يضيف `body` كما أُرسل تمامًا و`attempts` الخاصة به، كلٌّ منها مع `response_status` الذي أجابت به نقطة النهاية لديك (يغيب حين لا يعود شيء، كما في انتهاء المهلة)، و`error` عند الفشل.

تكون `status` التسليم واحدة مما يلي:

| الحالة      | المعنى                                          |
| ----------- | ----------------------------------------------- |
| `pending`   | لم يُسلَّم بعد؛ ما زال modlet يحاول.            |
| `succeeded` | قبلته نقطة النهاية لديك.                        |
| `failed`    | استسلم modlet بعد آخر إعادة.                    |
| `skipped`   | كان webhook في حالة `inactive` حين جاء دوره.    |

## تعديل webhook

- يغيّر `PATCH /webhooks/{id}` كلًّا من `url` و`description` و`status` و`global` و`events`؛ وتعيد `events` الفارغة الحدثين الافتراضيين. لا يتلقى webhook في حالة `inactive` شيئًا، ولا حتى أحداث البلاغات المسجّلة حين كان نشطًا.
- يصدر `POST /webhooks/{id}/rotate-secret` سرًّا جديدًا ويعيده. يتوقف القديم عن التوقيع فورًا، بما في ذلك عمليات الإعادة، فحدّث منصتك مباشرة بعد ذلك.
