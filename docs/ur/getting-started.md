---
title: آغاز
description: modlet چلائیں، ایک ٹوکن جاری کریں اور پہلی رپورٹ کی نگرانی کریں۔
---

یہ صفحہ آپ کی مشین پر modlet چلاتا ہے اور ایک رپورٹ کی شروع سے آخر تک نگرانی کرتا ہے۔

## 1. بائنری حاصل کریں

[تازہ ترین ریلیز](https://github.com/lucaaaaum/modlet/releases/latest) سے اپنے سسٹم کی بائنری ڈاؤن لوڈ کریں (`x86_64-linux` یا `aarch64-linux`)، یا سورس سے بنائیں:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

NixOS پر اس کی جگہ ماڈیول استعمال کریں؛ [کنفیگریشن](configuration.md#nixos-پر) دیکھیں۔

## 2. اسے شروع کریں

modlet کو PostgreSQL ڈیٹابیس چاہیے۔ شروع ہوتے وقت وہ اپنا اسکیما خود بناتا اور مائیگریٹ کرتا ہے۔

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` ڈیٹابیس میں پرووائیڈرز کی API کلیدیں انکرپٹ کرتی ہے۔ اسے ایک بار `openssl rand -base64 32` سے بنائیں اور محفوظ رکھیں: اس سے انکرپٹ کی گئی کلیدیں کسی دوسری سے نہیں پڑھی جا سکتیں۔

API پورٹ `8080` پر سنتا ہے۔ `GET /ping` کو ٹوکن نہیں چاہیے اور یہ بتاتا ہے کہ API چل رہا ہے۔ باقی ترتیبات [کنفیگریشن](configuration.md) میں ہیں۔

## 3. ٹوکن جاری کریں

باقی ہر درخواست کو API ٹوکن چاہیے۔ ٹوکن کے بغیر API پہلا ٹوکن جاری نہیں کر سکتا، اس لیے بائنری خود اسے براہِ راست ڈیٹابیس میں جاری کرتی ہے:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

ٹوکن صرف ایک بار دکھایا جاتا ہے۔ اسے محفوظ رکھیں: modlet صرف اس کا ہیش رکھتا ہے۔ یہ `administrator` گروپ میں ہوتا ہے، جو سب کچھ کر سکتا ہے؛ اپنے پلیٹ فارمز کو محدود [گروپوں](authentication.md#اجازتوں-کے-گروپ) کے ٹوکن دیں۔

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. فراہم کنندہ درج کریں

فراہم کنندہ کسی LLM API پر ایک اکاؤنٹ ہے۔ اس کا `name` ان ماڈلز کا سابقہ بنتا ہے جو آپ بعد میں چنیں گے۔

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

دوسری اقسام کے لیے، بشمول Ollama اور کوئی بھی OpenAI کے موافق سرور، [فراہم کنندگان](providers.md) دیکھیں۔

## 5. رپورٹ درج کریں

رپورٹ `payload` میں شکایت والا مواد لے جاتی ہے، کسی بھی شکل میں، اور وہ سیٹ اپ جس سے اس کی نگرانی ہوگی۔ یہاں سیٹ اپ اِن لائن دیا گیا ہے، اور ایجنٹ سے `explanation` میں اپنا فیصلہ سمجھانے کو کہتا ہے؛ جو چیز آپ ایک سے زیادہ بار درج کرتے ہیں، اس کے لیے ایک [پروفائل](profiles.md) بنائیں اور اس کا Id بھیجیں۔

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
          "explanation": { "type": "string", "description": "آپ اس فیصلے تک کیوں پہنچے، ایک یا دو جملوں میں" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "یہاں تمہیں کوئی نہیں چاہتا۔ لاگ آف کرو اور پھر کبھی مت آنا۔"
    }
  }'
```

جواب میں رپورٹ ملتی ہے، `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. فیصلہ پڑھیں

ایجنٹ کا کام ختم ہونے پر رپورٹ `reviewed` ہو جاتی ہے، اور اس کے جائزے میں فیصلہ ہوتا ہے:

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
        "explanation": "تبصرے میں ایک صارف کے خلاف دشمنی کے سوا کچھ نہیں، جو ہراسانی ہے۔"
      },
      …
    }
  ]
}
```

فیصلہ ہمیشہ ہوتا ہے؛ `explanation` اس لیے ہے کہ رپورٹ نے اسے مانگا۔ آپ کے پلیٹ فارم کو جو بھی فیلڈ چاہیے، وہ اسی طرح مانگی جا سکتی ہے؛ دیکھیں [جائزے](reviews.md#اضافی-فیلڈز)۔

بار بار پوچھنا بھی چلتا ہے، مگر پلیٹ فارم عموماً اطلاع پانا پسند کرتا ہے: ایک [ویب ہُک](webhooks.md) درج کریں اور اسے رپورٹ کے `webhooks` میں شامل کریں۔
