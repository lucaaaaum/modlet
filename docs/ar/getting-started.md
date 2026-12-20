---
title: البدء
description: شغّل modlet، وأصدر رمزًا، وأشرف على أول بلاغ.
---

تشغّل هذه الصفحة modlet على جهازك وتشرف على بلاغ واحد من البداية إلى النهاية.

## 1. احصل على الملف التنفيذي

نزّل الملف التنفيذي لنظامك من [أحدث إصدار](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` أو `aarch64-linux`)، أو ابنِه من المصدر:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

على NixOS، استخدم الوحدة بدلًا من ذلك؛ راجع [الإعدادات](configuration.md#على-nixos).

## 2. شغّله

يحتاج modlet إلى قاعدة بيانات PostgreSQL. ينشئ مخططه ويرحّله بنفسه عند الإقلاع.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

يشفّر `MODLET_ENCRYPTION_KEY` مفاتيح واجهات المزوّدين في قاعدة البيانات. أنشئه مرة واحدة بـ `openssl rand -base64 32` واحتفظ به: لا يمكن قراءة المفاتيح المشفّرة به بمفتاح آخر.

تستمع الواجهة على المنفذ `8080`. لا يحتاج `GET /ping` إلى رمز، ويخبرك بأنها تعمل. تسرد صفحة [الإعدادات](configuration.md) بقية الخيارات.

## 3. أصدر رمزًا

تحتاج كل الطلبات الأخرى إلى رمز للواجهة. لا تستطيع الواجهة إصدار الرمز الأول دون رمز، لذا يصدره الملف التنفيذي نفسه مباشرة في قاعدة البيانات:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

يُعرض الرمز مرة واحدة فقط. احفظه: لا يحتفظ modlet إلا بقيمته المُجزّأة (hash). ينتمي إلى مجموعة `administrator`، التي يُسمح لها بكل شيء؛ أعطِ منصاتك رموزًا من [مجموعات](authentication.md#مجموعات-الصلاحيات) أضيق.

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. سجّل مزوّدًا

المزوّد حساب على واجهة LLM. يصبح `name` الخاص به بادئةً للنماذج التي تختارها لاحقًا.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

راجع [المزوّدون](providers.md) للأنواع الأخرى، ومنها Ollama وأي خادم متوافق مع OpenAI.

## 5. سجّل بلاغًا

يحمل البلاغ المحتوى المُبلَّغ عنه في `payload`، بأي شكل، والإعداد الذي يُشرف عليه به. هنا يُمرَّر الإعداد مضمّنًا في الطلب، ويطلب من الوكيل أن يشرح حكمه في `explanation`؛ ولما تسجّله أكثر من مرة، أنشئ [ملف إعداد](profiles.md) وأرسل معرّفه (Id).

```sh
curl http://localhost:8080/reports \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "configuration": {
      "model": "openai/gpt-5",
      "extra_review_schema": {
        "type": "object",
        "properties": {
          "explanation": { "type": "string", "description": "لماذا توصلت إلى هذا الحكم، في جملة أو جملتين" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "لا أحد يريدك هنا. اخرج ولا تعد أبدًا."
    }
  }'
```

الرد هو البلاغ، في حالة `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. اقرأ الحكم

حين ينتهي الوكيل، يصبح البلاغ `reviewed`، وتحمل مراجعته الحكم:

```sh
curl "http://localhost:8080/reviews?report_id=019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04" \
  -H "Authorization: Bearer $MODLET_TOKEN"
```

```json
{
  "total_count": 1,
  "items": [
    {
      "status": "positive",
      "extra": {
        "explanation": "التعليق يستهدف مستخدمًا بعدائية ولا شيء غيرها، وهذا تحرّش."
      },
      …
    }
  ]
}
```

الحكم موجود دائمًا؛ أما `explanation` فموجود لأن البلاغ طلبه. ويُطلب أي حقل تحتاجه منصتك بالطريقة نفسها؛ راجع [المراجعات](reviews.md#حقول-إضافية).

الاستعلام الدوري يعمل، لكن المنصة تفضّل عادةً أن تُبلَّغ: سجّل [webhook](webhooks.md) وأضفه إلى `webhooks` الخاصة بالبلاغ.
