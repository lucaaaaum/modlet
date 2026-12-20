---
title: শুরু করা
description: modlet চালান, একটি টোকেন ইস্যু করুন এবং প্রথম রিপোর্ট মডারেট করুন।
---

এই পাতায় আপনার মেশিনে modlet চালিয়ে একটি রিপোর্ট শুরু থেকে শেষ পর্যন্ত মডারেট করা হবে।

## ১. বাইনারি সংগ্রহ করুন

[সর্বশেষ রিলিজ](https://github.com/lucaaaaum/modlet/releases/latest) থেকে আপনার সিস্টেমের বাইনারি ডাউনলোড করুন (`x86_64-linux` বা `aarch64-linux`), অথবা সোর্স থেকে বিল্ড করুন:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

NixOS-এ এর বদলে মডিউল ব্যবহার করুন; [কনফিগারেশন](configuration.md#nixos-এ) দেখুন।

## ২. চালু করুন

modlet-এর একটি PostgreSQL ডেটাবেস লাগে। চালু হওয়ার সময় এটি নিজেই স্কিমা তৈরি ও মাইগ্রেট করে।

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` ডেটাবেসে প্রোভাইডারদের API কী এনক্রিপ্ট করে। `openssl rand -base64 32` দিয়ে একবার তৈরি করুন এবং রেখে দিন: এটি দিয়ে এনক্রিপ্ট করা কী অন্য কোনোটি দিয়ে পড়া যায় না।

API `8080` পোর্টে শোনে। `GET /ping`-এ টোকেন লাগে না, এবং এটি জানায় যে API চালু আছে। বাকি সেটিং [কনফিগারেশন](configuration.md)-এ আছে।

## ৩. একটি টোকেন ইস্যু করুন

বাকি সব অনুরোধে API টোকেন লাগে। টোকেন ছাড়া API প্রথম টোকেন ইস্যু করতে পারে না, তাই বাইনারি নিজেই সেটি সরাসরি ডেটাবেসে ইস্যু করে:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

টোকেনটি একবারই দেখানো হয়। সেটি সংরক্ষণ করুন: modlet শুধু তার হ্যাশ রাখে। এটি `administrator` গোষ্ঠীর, যা সবকিছু করতে পারে; আপনার প্ল্যাটফর্মগুলোকে আরও সীমিত [গোষ্ঠীর](authentication.md#অনুমতি-গোষ্ঠী) টোকেন দিন।

```sh
export MODLET_TOKEN='modlet_…'
```

## ৪. একটি প্রোভাইডার নিবন্ধন করুন

প্রোভাইডার হলো কোনো LLM API-তে একটি অ্যাকাউন্ট। এর `name` পরে বেছে নেওয়া মডেলগুলোর উপসর্গ হয়।

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

অন্যান্য ধরনের জন্য, Ollama এবং যেকোনো OpenAI-সামঞ্জস্যপূর্ণ সার্ভারসহ, [প্রোভাইডার](providers.md) দেখুন।

## ৫. একটি রিপোর্ট জমা দিন

রিপোর্ট `payload`-এ অভিযোগ করা কনটেন্ট বহন করে, যেকোনো আকারে, এবং যে সেটআপে সেটি মডারেট হবে। এখানে সেটআপ ইনলাইনে দেওয়া হয়েছে, আর এজেন্টকে `explanation`-এ তার রায় ব্যাখ্যা করতে বলে; যা আপনি একাধিকবার জমা দেন, তার জন্য একটি [প্রোফাইল](profiles.md) তৈরি করে তার Id পাঠান।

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
          "explanation": { "type": "string", "description": "আপনি কেন এই রায়ে পৌঁছালেন, এক বা দুই বাক্যে" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "এখানে কেউ তোমাকে চায় না। লগ অফ করো আর কখনো ফিরে এসো না।"
    }
  }'
```

উত্তরে রিপোর্টটি আসে, `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## ৬. রায় পড়ুন

এজেন্টের কাজ শেষ হলে রিপোর্টটি `reviewed` হয়, আর তার পর্যালোচনায় রায় থাকে:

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
        "explanation": "মন্তব্যটি একজন ব্যবহারকারীর প্রতি শত্রুতা ছাড়া আর কিছু নয়, যা হয়রানি।"
      },
      …
    }
  ]
}
```

রায় সবসময় থাকে; `explanation` আছে কারণ রিপোর্টটি সেটি চেয়েছিল। আপনার প্ল্যাটফর্মের দরকারি যেকোনো ফিল্ড একইভাবে চাওয়া যায়; দেখুন [পর্যালোচনা](reviews.md#অতিরিক্ত-ফিল্ড)।

বারবার জিজ্ঞেস করাও চলে, তবে প্ল্যাটফর্ম সাধারণত খবর পেতে চায়: একটি [ওয়েবহুক](webhooks.md) নিবন্ধন করে সেটি রিপোর্টের `webhooks`-এ যোগ করুন।
