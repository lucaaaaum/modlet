---
title: المصادقة
description: رموز الواجهة البرمجية، وكيف تصدر أولها، وكيف تُبطلها.
---

يحتاج كل طلب، عدا `/ping` و`/docs` ومواصفة OpenAPI، إلى رمز للواجهة البرمجية:

```http
Authorization: Bearer modlet_…
```

الرمز المفقود أو المجهول أو المنتهي أو المُبطَل يتلقّى الرد نفسه: `401`.

## الرمز الأول

لا تستطيع الواجهة إصدار رمز لمن لا يملك أي رمز، لذا يأتي الأول من الملف التنفيذي `modlet`، على قاعدة البيانات نفسها التي تستخدمها الواجهة:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

استخدم الأمر نفسه إن فقدت كل رموزك يومًا.

## رموز أخرى

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| الحقل             | الوصف                                                                        |
| ----------------- | ---------------------------------------------------------------------------- |
| `name`            | لمن صدر الرمز. فريد؛ حروف إنجليزية صغيرة وأرقام و`-` و`_`.                    |
| `expires_in_days` | عدد الأيام حتى انتهاء صلاحيته، من 1 إلى 3650.                                 |
| `never_expires`   | `true` لرمز لا تنتهي صلاحيته. أرسل هذا أو `expires_in_days`، لا كليهما.        |

يحمل الرد الرمز في `token`. لا يُعرض إلا في تلك اللحظة: يحتفظ modlet بقيمة SHA-256 المُجزّأة له، ولا يحتفظ بالرمز نفسه أبدًا.

يسرد `GET /tokens` و`GET /tokens/{id}` الرموز، دون السرّ.

## الإبطال

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

الإبطال نهائي: لا يمكن إعادة تفعيل رمز مُبطَل، لأن الرموز تُبطَل لأنها تسرّبت. أصدر رمزًا جديدًا بدلًا منه.
