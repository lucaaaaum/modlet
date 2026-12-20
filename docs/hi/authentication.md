---
title: प्रमाणीकरण
description: API टोकन, पहला टोकन कैसे जारी करें और टोकन कैसे रद्द करें।
---

`/ping`, `/docs` और OpenAPI स्पेसिफ़िकेशन को छोड़कर हर अनुरोध को API टोकन चाहिए:

```http
Authorization: Bearer modlet_…
```

गायब, अनजान, समाप्त या रद्द टोकन को एक जैसा `401` मिलता है।

## पहला टोकन

API उसे टोकन जारी नहीं कर सकता जिसके पास एक भी नहीं है, इसलिए पहला टोकन `modlet` बाइनरी से आता है, उसी डेटाबेस पर जिस पर API चलता है:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

अगर कभी सारे टोकन खो जाएँ, तो यही कमांड इस्तेमाल करें।

## और टोकन

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| फ़ील्ड             | विवरण                                                                       |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | टोकन किसके लिए है। अनोखा; छोटे अक्षर, अंक, `-` और `_`।                       |
| `expires_in_days` | समाप्त होने तक के दिन, 1 से 3650 तक।                                         |
| `never_expires`   | कभी समाप्त न होने वाले टोकन के लिए `true`। यह या `expires_in_days` दें, दोनों नहीं। |

जवाब में टोकन `token` में आता है। यह सिर्फ़ उसी समय दिखता है: modlet इसका SHA-256 हैश रखता है, ख़ुद टोकन कभी नहीं।

`GET /tokens` और `GET /tokens/{id}` टोकनों की सूची देते हैं, बिना सीक्रेट के।

## रद्द करना

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

रद्द करना अंतिम है: रद्द टोकन फिर से सक्रिय नहीं हो सकता, क्योंकि टोकन लीक होने की वजह से ही रद्द किए जाते हैं। उसकी जगह नया जारी करें।
