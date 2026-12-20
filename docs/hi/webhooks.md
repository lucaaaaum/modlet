---
title: वेबहुक
description: रिपोर्टों के साथ जो होता है उसकी सूचना पाएँ, और पुष्टि करें कि वह modlet था।
---

बार-बार पूछने के बजाय, अपने प्लेटफ़ॉर्म का एक एंडपॉइंट webhook के रूप में दर्ज करें, और जब किसी रिपोर्ट के साथ कुछ होता है (वह दर्ज होती है, समीक्षा होती है, विफल होती है, और भी) तो modlet उसे POST भेजता है।

```sh
curl http://localhost:8080/webhooks \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum", "url": "https://forum.example.com/hooks/modlet" }'
```

`url` में `https` होना चाहिए, या लोकल मशीन पर `http`। जवाब में वेबहुक का `secret` आता है, जो हर डिलीवरी पर हस्ताक्षर करता है। यह सिर्फ़ उसी समय दिखता है, इसलिए इसे सँभालकर रखें।

फिर webhook का Id किसी प्रोफ़ाइल या रिपोर्ट के `webhooks` में जोड़ें, और उसे उन रिपोर्टों की सूचना मिलती है। या इसे `"global": true` के साथ बनाएँ ताकि हर रिपोर्ट की सूचना मिले, जैसे किसी डैशबोर्ड को चाहिए। ग्लोबल webhook किसी प्रोफ़ाइल या रिपोर्ट में नहीं जोड़ा जा सकता, और जिन प्रोफ़ाइलों में वह ग्लोबल होने से पहले जोड़ा गया था वे उसे रखती हैं, बिना कुछ दो बार पहुँचे।

## इवेंट

| इवेंट | कब | `data` |
| --- | --- | --- |
| `report.registered` | रिपोर्ट दर्ज हुई। | `report` |
| `report.reviewed` | एजेंट किसी फ़ैसले पर पहुँचा। | `report` और `review` |
| `report.failed` | मॉडरेशन ने रिपोर्ट छोड़ दी। | `report` |
| `report.canceled` | रिपोर्ट रद्द हुई। | `report` |
| `report.reprocessed` | रिपोर्ट वापस `pending` हुई। | `report` |
| `attempt.finished` | एक कोशिश ख़त्म हुई, सफल या विफल। | `report` और `attempt` |
| `tool_call.finished` | एजेंट ने एक MCP टूल बुलाया। उसकी कोशिश ख़त्म होने पर, `attempt.finished` से पहले बताया जाता है। | `report`, `attempt` और `tool_call` |

Webhook को `report.reviewed` और `report.failed` मिलते हैं, जब तक कि वह बनाते या बदलते समय अपने `events` न चुने, जैसे `"events": ["attempt.finished", "tool_call.finished"]`।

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

`report`, `review`, `attempt` और `tool_call` का ढाँचा API जैसा ही है।

## डिलीवरी की पुष्टि

डिलीवरी [Standard Webhooks](https://www.standardwebhooks.com) का पालन करती हैं, इसलिए उसकी लाइब्रेरी ज़्यादातर भाषाओं में इनकी पुष्टि करती हैं। हर डिलीवरी में तीन हेडर होते हैं:

| हेडर                | मान                                                                         |
| ------------------- | --------------------------------------------------------------------------- |
| `webhook-id`        | इवेंट का Id, हर दोबारा कोशिश में एक जैसा: डुप्लिकेट अनदेखा करने के लिए इसका इस्तेमाल करें। |
| `webhook-timestamp` | कब भेजा गया, Unix सेकंड में: रीप्ले रोकने के लिए पुरानी डिलीवरी ठुकराएँ।          |
| `webhook-signature` | `v1,` और `{id}.{timestamp}.{body}` का HMAC-SHA256, base64 में।                |

```js
import { Webhook } from 'standardwebhooks';

const webhook = new Webhook(process.env.MODLET_WEBHOOK_SECRET); // whsec_…
const event = webhook.verify(rawBody, headers); // throws when the signature is wrong
```

पार्स करने से पहले कच्चे बॉडी की पुष्टि करें: हस्ताक्षर ठीक उन्हीं बाइट को कवर करता है जो modlet ने भेजे।

## दोबारा कोशिश

डिलीवरी स्वीकार करने के लिए कोई भी `2xx` लौटाएँ। बाक़ी कुछ भी, टाइमआउट (15 सेकंड) या रीडायरेक्ट, जिसे modlet फ़ॉलो नहीं करता, उसे विफल कर देता है, और बढ़ते अंतराल के साथ दोबारा कोशिश होती है। हर वेबहुक की अपनी डिलीवरी होती है, इसलिए बंद पड़ा एक एंडपॉइंट किसी दूसरे को देर नहीं कराता।

## वेबहुक बदलना

- `PATCH /webhooks/{id}` `url`, `description`, `status`, `global` और `events` बदलता है; ख़ाली `events` दोनों डिफ़ॉल्ट वापस लाता है। `inactive` webhook को कुछ नहीं मिलता, उन रिपोर्टों के इवेंट भी नहीं जो उसके सक्रिय रहते दर्ज हुईं।
- `POST /webhooks/{id}/rotate-secret` नया सीक्रेट जारी करता है और उसे लौटाता है। पुराना तुरंत हस्ताक्षर करना बंद कर देता है, दोबारा कोशिशों में भी, इसलिए इसके तुरंत बाद अपना प्लेटफ़ॉर्म अपडेट करें।
