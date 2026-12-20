---
title: প্রমাণীকরণ
description: API টোকেন, প্রথমটি কীভাবে ইস্যু করবেন এবং কীভাবে বাতিল করবেন।
---

`/ping`, `/docs` আর OpenAPI স্পেসিফিকেশন ছাড়া প্রতিটি অনুরোধে API টোকেন লাগে:

```http
Authorization: Bearer modlet_…
```

অনুপস্থিত, অচেনা, মেয়াদোত্তীর্ণ বা বাতিল টোকেন একই `401` পায়।

## প্রথম টোকেন

যার একটিও টোকেন নেই, API তাকে টোকেন ইস্যু করতে পারে না, তাই প্রথমটি আসে `modlet` বাইনারি থেকে, API-র একই ডেটাবেসে:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

কখনো সব টোকেন হারিয়ে ফেললে একই কমান্ড ব্যবহার করুন।

## আরও টোকেন

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| ফিল্ড             | বিবরণ                                                                       |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | টোকেনটি কার জন্য। অনন্য; ছোট হাতের অক্ষর, অঙ্ক, `-` ও `_`।                   |
| `expires_in_days` | মেয়াদ শেষ হওয়া পর্যন্ত দিন, 1 থেকে 3650।                                     |
| `never_expires`   | কখনো মেয়াদ শেষ না হওয়া টোকেনের জন্য `true`। এটি বা `expires_in_days` দিন, দুটো একসঙ্গে নয়। |

উত্তরে টোকেনটি থাকে `token`-এ। এটি শুধু তখনই দেখানো হয়: modlet এর একটি SHA-256 হ্যাশ রাখে, টোকেনটি নিজে কখনো নয়।

`GET /tokens` ও `GET /tokens/{id}` টোকেনের তালিকা দেয়, সিক্রেট ছাড়া।

## বাতিল করা

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

বাতিল করা চূড়ান্ত: বাতিল টোকেন আর সক্রিয় করা যায় না, কারণ টোকেন বাতিল করা হয় সেটি ফাঁস হয়ে গেছে বলেই। তার বদলে নতুন একটি ইস্যু করুন।
