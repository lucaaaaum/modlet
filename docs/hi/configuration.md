---
title: कॉन्फ़िगरेशन
description: modlet कौन-से एनवायरनमेंट वेरिएबल पढ़ता है, और NixOS मॉड्यूल।
---

modlet अपनी सेटिंग एनवायरनमेंट वेरिएबल से पढ़ता है। जिस मान का वह इस्तेमाल नहीं कर सकता, वह उसे कारण बताकर शुरू होने से रोक देता है, बजाय ऐसे डिफ़ॉल्ट के साथ चलने के जिसे आपने नहीं चुना।

| वेरिएबल                  | डिफ़ॉल्ट                                                              | विवरण                                                                                                                  |
| ------------------------ | -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL कनेक्शन स्ट्रिंग। modlet शुरू होते समय स्कीमा माइग्रेट करता है।                                              |
| `ENCRYPTION_KEY` | | ज़रूरी। base64 में 32 रैंडम बाइट, जैसे `openssl rand -base64 32` का आउटपुट, जो डेटाबेस में प्रोवाइडरों की API कुंजियाँ एन्क्रिप्ट करते हैं। इसे संभालकर रखें: अगर यह बदले, तो हर प्रोवाइडर की `api_key` फिर से सेट करें। |
| `PORT`                   | `8080`                                                               | वह पोर्ट जिस पर API सुनता है, 1 से 65535 तक।                                                                            |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | जब न रिपोर्ट का दर्ज होना और न उसकी प्रोफ़ाइल यह चुने, तब रिपोर्टों को [प्रॉम्प्ट इंजेक्शन से बचाव](reports.md#प्रॉम्प्ट-इंजेक्शन-से-बचाव) मिले या नहीं। |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | modlet रुकने पर चल रहे मॉडरेशन को पूरा होने के लिए कितना समय मिले, Go अवधि के रूप में, जैसे `60s` या `2m`।               |
| `SWEEP_INTERVAL`         | `1m`                                                                 | modlet कितनी बार उन रिपोर्टों को खोजकर `failed` चिह्नित करे जिनका मॉडरेशन छोड़ दिया गया, Go अवधि के रूप में, जैसे `1m`। |

## रुकना

`SIGINT` या `SIGTERM` मिलने पर modlet नए अनुरोध लेना बंद कर देता है, खुले अनुरोध पूरे करता है, और चल रहे मॉडरेशन को पूरा होने के लिए `JOB_GRACE_PERIOD` देता है। तब भी चल रहे मॉडरेशन रद्द हो जाते हैं और अगली शुरुआत पर दोबारा चलते हैं। दूसरा सिग्नल उसे तुरंत रोक देता है।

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` एक एनवायरनमेंट फ़ाइल है जिसमें `DATABASE_URL` और `ENCRYPTION_KEY` है। सर्विस शुरू होने पर systemd उसे लोड करता है, इसलिए वह कभी Nix store से नहीं गुज़रती, और sops-nix जैसे सीक्रेट मैनेजर के साथ काम करती है। मॉड्यूल `modlet` को सिस्टम के `PATH` में भी डालता है, [`modlet token create`](authentication.md) के लिए।
