---
title: शुरुआत करें
description: modlet चलाएँ, एक टोकन जारी करें और पहली रिपोर्ट मॉडरेट करें।
---

यह पेज आपकी मशीन पर modlet चलाता है और एक रिपोर्ट को शुरू से आख़िर तक मॉडरेट करता है।

## 1. बाइनरी पाएँ

[नवीनतम रिलीज़](https://github.com/lucaaaaum/modlet/releases/latest) से अपने सिस्टम की बाइनरी डाउनलोड करें (`x86_64-linux` या `aarch64-linux`), या सोर्स से बनाएँ:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

NixOS पर इसकी जगह मॉड्यूल इस्तेमाल करें; [कॉन्फ़िगरेशन](configuration.md#nixos-पर) देखें।

## 2. इसे शुरू करें

modlet को PostgreSQL डेटाबेस चाहिए। शुरू होते समय वह अपना स्कीमा ख़ुद बनाता और माइग्रेट करता है।

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` डेटाबेस में प्रोवाइडरों की API कुंजियाँ एन्क्रिप्ट करती है। इसे एक बार `openssl rand -base64 32` से बनाएँ और संभालकर रखें: इससे एन्क्रिप्ट की गई कुंजियाँ किसी दूसरी से नहीं पढ़ी जा सकतीं।

API पोर्ट `8080` पर सुनता है। `GET /ping` को टोकन नहीं चाहिए और यह बताता है कि API चल रहा है। बाक़ी सेटिंग [कॉन्फ़िगरेशन](configuration.md) में हैं।

## 3. टोकन जारी करें

बाक़ी हर अनुरोध को API टोकन चाहिए। बिना टोकन के API पहला टोकन जारी नहीं कर सकता, इसलिए बाइनरी उसे सीधे डेटाबेस में जारी करती है:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

यह टोकन सिर्फ़ एक बार दिखाता है। इसे सँभालकर रखें: modlet सिर्फ़ इसका हैश रखता है। यह `administrator` समूह में होता है, जो सब कुछ कर सकता है; अपने प्लेटफ़ॉर्म को सीमित [समूहों](authentication.md#अनुमति-समूह) के टोकन दें।

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. प्रोवाइडर दर्ज करें

प्रोवाइडर किसी LLM API पर एक खाता है। इसका `name` उन मॉडलों के आगे लगता है जिन्हें आप बाद में चुनेंगे।

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

दूसरे प्रकारों के लिए, जिनमें Ollama और कोई भी OpenAI-संगत सर्वर शामिल है, [प्रोवाइडर](providers.md) देखें।

## 5. रिपोर्ट दर्ज करें

रिपोर्ट `payload` में शिकायत वाला कंटेंट ले जाती है, किसी भी रूप में, और वह सेटअप जिससे उसका मॉडरेशन होगा। यहाँ सेटअप इनलाइन दिया गया है, और एजेंट से `explanation` में अपना फ़ैसला समझाने को कहता है; जो चीज़ आप एक से ज़्यादा बार दर्ज करते हैं, उसके लिए एक [प्रोफ़ाइल](profiles.md) बनाएँ और उसका Id भेजें।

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
          "explanation": { "type": "string", "description": "आप इस फ़ैसले पर क्यों पहुँचे, एक या दो वाक्यों में" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "यहाँ तुम्हें कोई नहीं चाहता। लॉग ऑफ़ करो और फिर कभी मत आना।"
    }
  }'
```

जवाब में रिपोर्ट मिलती है, `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. फ़ैसला पढ़ें

एजेंट का काम पूरा होने पर रिपोर्ट `reviewed` हो जाती है, और उसकी समीक्षा में फ़ैसला होता है:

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
        "explanation": "टिप्पणी में एक यूज़र के प्रति शत्रुता के सिवा कुछ नहीं है, जो उत्पीड़न है।"
      },
      …
    }
  ]
}
```

फ़ैसला हमेशा रहता है; `explanation` इसलिए है क्योंकि रिपोर्ट ने उसे माँगा। आपके प्लेटफ़ॉर्म को जो भी फ़ील्ड चाहिए, वह इसी तरह माँगा जा सकता है; देखें [समीक्षाएँ](reviews.md#अतिरिक्त-फ़ील्ड)।

बार-बार पूछना भी चलता है, पर प्लेटफ़ॉर्म आमतौर पर सूचना पाना पसंद करता है: एक [वेबहुक](webhooks.md) दर्ज करें और उसे रिपोर्ट के `webhooks` में जोड़ें।
