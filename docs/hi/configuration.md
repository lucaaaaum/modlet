---
title: कॉन्फ़िगरेशन
description: modlet कौन-सी कॉन्फ़िगरेशन फ़ाइल और एनवायरनमेंट वेरिएबल पढ़ता है, और NixOS मॉड्यूल।
---

modlet अपनी सेटिंग एक कॉन्फ़िगरेशन फ़ाइल, `modlet.toml`, और एनवायरनमेंट वेरिएबल से पढ़ता है, जो फ़ाइल की कुंजियों को बदल देते हैं। जिस मान का वह इस्तेमाल नहीं कर सकता, या जिस कुंजी को वह नहीं जानता, वह उसे कारण बताकर शुरू होने से रोक देता है, बजाय ऐसे डिफ़ॉल्ट के साथ चलने के जो आपने नहीं चुना।

| वेरिएबल                  | कुंजी | डिफ़ॉल्ट                                                              | विवरण                                                                                                                  |
| ------------------------ | --- | -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL कनेक्शन स्ट्रिंग। modlet शुरू होते समय स्कीमा माइग्रेट करता है।                                              |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | ज़रूरी। base64 में 32 रैंडम बाइट, जैसे `openssl rand -base64 32` का आउटपुट, जो डेटाबेस में प्रोवाइडरों की API कुंजियाँ एन्क्रिप्ट करते हैं। इसे संभालकर रखें: अगर यह बदले, तो हर प्रोवाइडर की `api_key` फिर से सेट करें। |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | वह पोर्ट जिस पर API सुनता है, 1 से 65535 तक।                                                                            |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | अंतर्निहित प्रॉम्प्ट | उन रिपोर्टों का सिस्टम प्रॉम्प्ट जिनका पंजीकरण और प्रोफ़ाइल कोई नहीं देते। [API](#api-से-सेटिंग-बदलना) से भी बदलता है। |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | जब न रिपोर्ट का दर्ज होना और न उसकी प्रोफ़ाइल यह चुने, तब रिपोर्टों को [प्रॉम्प्ट इंजेक्शन से बचाव](reports.md#प्रॉम्प्ट-इंजेक्शन-से-बचाव) मिले या नहीं। [API](#api-से-सेटिंग-बदलना) से भी बदलता है। |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | modlet रुकने पर चल रहे मॉडरेशन को पूरा होने के लिए कितना समय मिले, Go अवधि के रूप में, जैसे `60s` या `2m`।               |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | modlet कितनी बार उन रिपोर्टों को खोजकर `failed` चिह्नित करे जिनका मॉडरेशन छोड़ दिया गया, Go अवधि के रूप में, जैसे `1m`। |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | जिन रिपोर्टों की सबसे नई समीक्षा `positive` है, उन्हें कितने दिन रखा जाता है, 0 से 3650 तक; `0` उन्हें हमेशा रखता है। देखें [संग्रह अवधि](reports.md#संग्रह-अवधि)। [API](#api-से-सेटिंग-बदलना) से भी बदलती है। |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | यही, उन रिपोर्टों के लिए जिनकी सबसे नई समीक्षा `negative` है। |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | यही, उन रिपोर्टों के लिए जिनकी सबसे नई समीक्षा `inconclusive` है। |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | यही, `failed` और `canceled` रिपोर्टों के लिए, जिनकी कोई समीक्षा नहीं होती। |

## कॉन्फ़िगरेशन फ़ाइल

modlet `modlet.toml` को वर्किंग डायरेक्टरी में, फिर `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` और `/etc/modlet/` में ढूँढता है, और जो पहली मिले उसे पढ़ता है; `MODLET_CONFIG_FILE` इसकी जगह कोई और फ़ाइल बताता है। हर कुंजी वैकल्पिक है:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

रिपॉज़िटरी की `modlet.example.toml` हर कुंजी को उसके डिफ़ॉल्ट के साथ सूचीबद्ध करती है। डेटाबेस URL जैसे सीक्रेट फ़ाइल के बजाय एनवायरनमेंट में रखें।

## API से सेटिंग बदलना

`moderation.default_system_prompt` और `moderation.prompt_injection_guard` modlet के चलते हुए भी `GET` और `PATCH /system/settings` से बदल सकते हैं:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "आप एक कुकिंग फ़ोरम मॉडरेट करते हैं। …" } }'
```

`GET` हर सेटिंग को उसके `value` के साथ दिखाता है, और बताता है कि वह `locked` है या नहीं। जो सेटिंग कॉन्फ़िगरेशन फ़ाइल या एनवायरनमेंट तय करते हैं, वह लॉक रहती है: उसे बदलने पर `409 Conflict` मिलता है और कुछ नहीं बदलता, ताकि डिक्लेरेटिव डिप्लॉयमेंट ही सच्चाई का स्रोत रहे। रिपोर्ट दर्ज होते समय ये सेटिंग लेती है, अगर न उसका पंजीकरण और न उसकी प्रोफ़ाइल अपनी देते हैं; पहले से दर्ज रिपोर्टें अपनी रखती हैं।

[संग्रह अवधियाँ](reports.md#संग्रह-अवधि) इसी तरह बदलती हैं, `retention` के अंदर, जैसे `{ "retention": { "negative_days": 30 } }`, और हर घंटे होने वाले अगले रन से लागू होती हैं।

## रुकना

`SIGINT` या `SIGTERM` मिलने पर modlet नए अनुरोध लेना बंद कर देता है, खुले अनुरोध पूरे करता है, और चल रहे मॉडरेशन को पूरा होने के लिए `MODLET_JOB_GRACE_PERIOD` देता है। तब भी चल रहे मॉडरेशन रद्द हो जाते हैं और अगली शुरुआत पर दोबारा चलते हैं। दूसरा सिग्नल उसे तुरंत रोक देता है।

## NixOS पर

flake एक NixOS मॉड्यूल देता है जो modlet को systemd सर्विस के रूप में चलाता है:

```nix
{
  inputs.modlet.url = "github:lucaaaaum/modlet";

  outputs = { nixpkgs, modlet, ... }: {
    nixosConfigurations.host = nixpkgs.lib.nixosSystem {
      modules = [
        modlet.nixosModules.modlet
        {
          services.modlet = {
            enable = true;
            secretsFile = "/run/secrets/modlet";
          };
        }
      ];
    };
  };
}
```

| विकल्प                 | सेट करता है              |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | `modlet.toml` की बाकी कुंजियाँ |

`settings` उन कुंजियों को, जिन्हें बाकी विकल्प नहीं ढकते, सर्विस द्वारा पढ़ी जाने वाली `modlet.toml` में लिखता है, जैसे `settings.database.url = "…"`। वह फ़ाइल Nix store में जाती है, इसलिए सीक्रेट `secretsFile` में रखें।

`promptInjectionGuard` डिफ़ॉल्ट रूप से null है, जिससे सुरक्षा API पर छोड़ दी जाती है; आप जो भी विकल्प या `settings` कुंजी सेट करते हैं, वह अपनी सेटिंग को लॉक कर देती है।

`secretsFile` एक एनवायरनमेंट फ़ाइल है जिसमें `MODLET_DATABASE_URL` और `MODLET_ENCRYPTION_KEY` है। सर्विस शुरू होने पर systemd उसे लोड करता है, इसलिए वह कभी Nix store से नहीं गुज़रती, और sops-nix जैसे सीक्रेट मैनेजर के साथ काम करती है। मॉड्यूल `modlet` को सिस्टम के `PATH` में भी डालता है, [`modlet token create`](authentication.md) के लिए।
