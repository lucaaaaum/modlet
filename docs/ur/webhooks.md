---
title: ویب ہُکس
description: رپورٹس کے ساتھ جو ہوتا ہے اس کی اطلاع پائیں، اور تصدیق کریں کہ وہ modlet تھا۔
---

بار بار پوچھنے کے بجائے، اپنے پلیٹ فارم کا ایک اینڈ پوائنٹ webhook کے طور پر رجسٹر کریں، اور جب کسی رپورٹ کے ساتھ کچھ ہو (وہ درج ہو، اس کا جائزہ ہو، ناکام ہو، وغیرہ) تو modlet اسے POST بھیجتا ہے۔

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url` میں `https` ہونا چاہیے، یا مقامی مشین پر `http`۔ جواب میں ویب ہُک کا `secret` آتا ہے، جو ہر ترسیل پر دستخط کرتا ہے۔ یہ صرف اسی وقت دکھایا جاتا ہے، اس لیے اسے محفوظ رکھیں۔

پھر webhook کا Id کسی پروفائل یا رپورٹ کے `webhooks` میں شامل کریں، اور اسے ان رپورٹس کی اطلاع ملتی ہے۔ یا اسے `"global": true` کے ساتھ بنائیں تاکہ ہر رپورٹ کی اطلاع ملے، جیسے کسی ڈیش بورڈ کو چاہیے۔ گلوبل webhook کسی پروفائل یا رپورٹ میں شامل نہیں کیا جا سکتا، اور جن پروفائلز میں وہ گلوبل ہونے سے پہلے شامل کیا گیا تھا وہ اسے رکھتے ہیں، بغیر اس کے کہ کچھ دو بار پہنچے۔

## ایونٹس

| ایونٹ | کب | `data` |
| --- | --- | --- |
| `report.registered` | رپورٹ درج ہوئی۔ | `report` |
| `report.reviewed` | ایجنٹ کسی فیصلے پر پہنچا۔ | `report` اور `review` |
| `report.failed` | نگرانی نے رپورٹ چھوڑ دی۔ | `report` |
| `report.canceled` | رپورٹ منسوخ ہوئی۔ | `report` |
| `report.reprocessed` | رپورٹ واپس `pending` ہوئی۔ | `report` |
| `attempt.finished` | ایک کوشش ختم ہوئی، کامیاب یا ناکام۔ | `report` اور `attempt` |
| `tool_call.finished` | ایجنٹ نے ایک MCP ٹول بلایا۔ اس کی کوشش ختم ہونے پر، `attempt.finished` سے پہلے بتایا جاتا ہے۔ | `report`, `attempt` اور `tool_call` |

ایک webhook کو `report.reviewed` اور `report.failed` ملتے ہیں، جب تک کہ وہ بناتے یا بدلتے وقت اپنے `events` نہ چنے، جیسے `"events": ["attempt.finished", "tool_call.finished"]`۔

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

`report`، `review`، `attempt` اور `tool_call` کی ساخت API جیسی ہے۔

## ترسیل کی تصدیق

ترسیلیں [Standard Webhooks](https://www.standardwebhooks.com) کی پیروی کرتی ہیں، اس لیے اس کی لائبریریاں زیادہ تر زبانوں میں ان کی تصدیق کرتی ہیں۔ ہر ترسیل میں تین ہیڈرز ہوتے ہیں:

| ہیڈر                | قدر                                                                         |
| ------------------- | --------------------------------------------------------------------------- |
| `webhook-id`        | ایونٹ کا Id، ہر دوبارہ کوشش میں ایک جیسا: نقلیں نظر انداز کرنے کے لیے اسے استعمال کریں۔ |
| `webhook-timestamp` | کب بھیجی گئی، Unix سیکنڈز میں: ری پلے روکنے کے لیے پرانی ترسیلیں مسترد کریں۔     |
| `webhook-signature` | `v1,` اور `{id}.{timestamp}.{body}` کا HMAC-SHA256، base64 میں۔               |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

پارس کرنے سے پہلے خام باڈی کی تصدیق کریں: دستخط بالکل انہی بائٹس کا احاطہ کرتا ہے جو modlet نے بھیجے۔

## دوبارہ کوششیں

ترسیل قبول کرنے کے لیے کوئی بھی `2xx` لوٹائیں۔ باقی کچھ بھی، ٹائم آؤٹ (15 سیکنڈ) یا ری ڈائریکٹ، جس کی modlet پیروی نہیں کرتا، اسے ناکام کر دیتا ہے، اور بڑھتے وقفے کے ساتھ دوبارہ کوشش ہوتی ہے۔ ہر ویب ہُک کی اپنی ترسیل ہوتی ہے، اس لیے بند پڑا ایک اینڈپوائنٹ کسی دوسرے کو دیر نہیں کرواتا۔

## ترسیل کی تاریخ

modlet ہر ترسیل اور اسے بھیجنے کی ہر کوشش درج کرتا ہے، تاکہ آپ دیکھ سکیں کہ کوئی ایونٹ آپ کے پلیٹ فارم تک پہنچا یا نہیں۔

- `GET /webhooks/{id}/deliveries` کسی ویب ہُک کی ترسیلات کی فہرست دیتا ہے، سب سے نئی پہلے۔ انہیں `status` اور `report_id` سے چھانیں۔
- `GET /webhooks/{id}/deliveries/{deliveryId}` ساتھ میں `body` بالکل ویسا ہی دیتا ہے جیسا بھیجا گیا تھا، اور اس کی `attempts`، ہر ایک کے ساتھ وہ `response_status` جو آپ کے اینڈپوائنٹ نے لوٹایا (کچھ واپس نہ آنے پر، جیسے ٹائم آؤٹ میں، یہ نہیں ہوتا) اور، ناکامی پر، `error`۔

کسی ترسیل کا `status` ان میں سے ایک ہوتا ہے:

| حالت        | مطلب                                                 |
| ----------- | ---------------------------------------------------- |
| `pending`   | ابھی نہیں پہنچی؛ modlet اب بھی کوشش کر رہا ہے۔        |
| `succeeded` | آپ کے اینڈپوائنٹ نے اسے قبول کر لیا۔                  |
| `failed`    | آخری کوشش کے بعد modlet نے ہار مان لی۔                |
| `skipped`   | اس کی باری آنے پر ویب ہُک `inactive` تھا۔             |

## ویب ہُک بدلنا

- `PATCH /webhooks/{id}` `url`، `description`، `status`، `global` اور `events` بدلتا ہے؛ خالی `events` دونوں ڈیفالٹ واپس لاتا ہے۔ `inactive` webhook کو کچھ نہیں ملتا، ان رپورٹس کے ایونٹس بھی نہیں جو اس کے فعال رہتے درج ہوئیں۔
- `POST /webhooks/{id}/rotate-secret` نیا سیکرٹ جاری کر کے لوٹاتا ہے۔ پرانا فوراً دستخط کرنا بند کر دیتا ہے، دوبارہ کوششوں میں بھی، اس لیے اس کے فوراً بعد اپنا پلیٹ فارم اپ ڈیٹ کریں۔
