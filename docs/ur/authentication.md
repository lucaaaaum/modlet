---
title: تصدیق
description: API ٹوکن، پہلا ٹوکن کیسے جاری کریں اور ٹوکن کیسے منسوخ کریں۔
---

`/ping`، `/docs` اور OpenAPI تفصیل کے سوا ہر درخواست کو API ٹوکن چاہیے:

```http
Authorization: Bearer modlet_…
```

غائب، نامعلوم، میعاد ختم یا منسوخ ٹوکن کو ایک جیسا `401` ملتا ہے۔

## پہلا ٹوکن

API اسے ٹوکن جاری نہیں کر سکتا جس کے پاس ایک بھی نہ ہو، اس لیے پہلا ٹوکن `modlet` بائنری سے آتا ہے، اسی ڈیٹابیس پر جس پر API چلتا ہے:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

اگر کبھی سارے ٹوکن کھو جائیں تو یہی کمانڈ استعمال کریں۔

## مزید ٹوکن

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| فیلڈ              | تفصیل                                                                       |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | ٹوکن کس کے لیے ہے۔ منفرد؛ انگریزی کے چھوٹے حروف، اعداد، `-` اور `_`۔         |
| `expires_in_days` | میعاد ختم ہونے تک کے دن، 1 سے 3650 تک۔                                      |
| `never_expires`   | کبھی ختم نہ ہونے والے ٹوکن کے لیے `true`۔ یہ یا `expires_in_days` دیں، دونوں نہیں۔ |

جواب میں ٹوکن `token` میں آتا ہے۔ یہ صرف اسی وقت دکھایا جاتا ہے: modlet اس کا SHA-256 ہیش رکھتا ہے، خود ٹوکن کبھی نہیں۔

`GET /tokens` اور `GET /tokens/{id}` ٹوکنوں کی فہرست دیتے ہیں، سیکرٹ کے بغیر۔

## منسوخ کرنا

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

منسوخی حتمی ہے: منسوخ ٹوکن دوبارہ فعال نہیں ہو سکتا، کیونکہ ٹوکن اسی لیے منسوخ کیے جاتے ہیں کہ وہ لیک ہو گئے۔ اس کی جگہ نیا جاری کریں۔
