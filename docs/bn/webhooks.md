---
title: ওয়েবহুক
description: রিপোর্টের সঙ্গে যা ঘটে তার খবর পান, এবং যাচাই করুন যে সেটি modlet ছিল।
---

বারবার জিজ্ঞেস করার বদলে, আপনার প্ল্যাটফর্মের একটি এন্ডপয়েন্ট webhook হিসেবে নিবন্ধন করুন, আর কোনো রিপোর্টের সঙ্গে কিছু ঘটলে (জমা হলে, পর্যালোচনা হলে, ব্যর্থ হলে, ইত্যাদি) modlet তাতে POST পাঠায়।

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url`-এ `https` থাকতে হবে, বা লোকাল মেশিনে `http`। উত্তরে ওয়েবহুকের `secret` থাকে, যা প্রতিটি ডেলিভারিতে স্বাক্ষর করে। এটি শুধু তখনই দেখানো হয়, তাই সংরক্ষণ করুন।

তারপর webhook-এর Id কোনো প্রোফাইল বা রিপোর্টের `webhooks`-এ যোগ করুন, তাহলে সেটি ওই রিপোর্টগুলোর খবর পায়। অথবা `"global": true` দিয়ে তৈরি করুন, যাতে সব রিপোর্টের খবর পায়, যেমন একটি ড্যাশবোর্ডের দরকার। গ্লোবাল webhook কোনো প্রোফাইল বা রিপোর্টে যোগ করা যায় না, আর গ্লোবাল হওয়ার আগে যেসব প্রোফাইলে সেটি যোগ হয়েছিল সেগুলো তা রেখে দেয়, কোনো কিছু দুবার না পৌঁছে।

## ইভেন্ট

| ইভেন্ট | কখন | `data` |
| --- | --- | --- |
| `report.registered` | রিপোর্ট জমা হয়েছে। | `report` |
| `report.reviewed` | এজেন্ট একটি রায়ে পৌঁছেছে। | `report` ও `review` |
| `report.failed` | মডারেশন রিপোর্টটি ছেড়ে দিয়েছে। | `report` |
| `report.canceled` | রিপোর্ট বাতিল হয়েছে। | `report` |
| `report.reprocessed` | রিপোর্ট আবার `pending` হয়েছে। | `report` |
| `attempt.finished` | একটি চেষ্টা শেষ হয়েছে, সফল বা ব্যর্থ। | `report` ও `attempt` |
| `tool_call.finished` | এজেন্ট একটি MCP টুল ডেকেছে। তার চেষ্টা শেষ হলে, `attempt.finished`-এর আগে জানানো হয়। | `report`, `attempt` ও `tool_call` |

একটি webhook `report.reviewed` ও `report.failed` পায়, যদি না তৈরি বা পরিবর্তনের সময় সে নিজের `events` বেছে নেয়, যেমন `"events": ["attempt.finished", "tool_call.finished"]`।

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

`report`, `review`, `attempt` ও `tool_call`-এর গঠন API-এর মতোই।

## ডেলিভারি যাচাই করা

ডেলিভারিগুলো [Standard Webhooks](https://www.standardwebhooks.com) মেনে চলে, তাই বেশিরভাগ ভাষায় এর লাইব্রেরি সেগুলো যাচাই করতে পারে। প্রতিটিতে তিনটি হেডার থাকে:

| হেডার               | মান                                                                         |
| ------------------- | --------------------------------------------------------------------------- |
| `webhook-id`        | ইভেন্টের Id, প্রতিটি পুনঃচেষ্টায় একই: সদৃশ ডেলিভারি উপেক্ষা করতে এটি ব্যবহার করুন। |
| `webhook-timestamp` | কখন পাঠানো হয়েছে, Unix সেকেন্ডে: রিপ্লে ঠেকাতে পুরোনোগুলো প্রত্যাখ্যান করুন।      |
| `webhook-signature` | `v1,` এবং `{id}.{timestamp}.{body}`-এর HMAC-SHA256, base64-এ।                 |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

পার্স করার আগে কাঁচা বডি যাচাই করুন: স্বাক্ষর modlet-এর পাঠানো হুবহু বাইটগুলোকেই ঢাকে।

## পুনঃচেষ্টা

ডেলিভারি গ্রহণ করতে যেকোনো `2xx` দিয়ে উত্তর দিন। অন্য যেকোনো কিছু, টাইমআউট (15 সেকেন্ড) বা রিডাইরেক্ট, যা modlet অনুসরণ করে না, সেটিকে ব্যর্থ করে, এবং ক্রমবর্ধমান বিরতিতে আবার চেষ্টা করা হয়। প্রতিটি ওয়েবহুক নিজের ডেলিভারি পায়, তাই বন্ধ থাকা একটি এন্ডপয়েন্ট অন্য কাউকে দেরি করায় না।

## ওয়েবহুক বদলানো

- `PATCH /webhooks/{id}` `url`, `description`, `status`, `global` ও `events` বদলায়; খালি `events` দুটি ডিফল্ট ফিরিয়ে আনে। `inactive` webhook কিছুই পায় না, এমনকি সেটি সক্রিয় থাকাকালীন জমা হওয়া রিপোর্টের ইভেন্টও না।
- `POST /webhooks/{id}/rotate-secret` নতুন সিক্রেট ইস্যু করে ফেরত দেয়। পুরোনোটি সঙ্গে সঙ্গে স্বাক্ষর করা বন্ধ করে, পুনঃচেষ্টাসহ, তাই এর ঠিক পরেই আপনার প্ল্যাটফর্ম হালনাগাদ করুন।
