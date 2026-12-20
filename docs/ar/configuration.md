---
title: الإعدادات
description: متغيرات البيئة التي يقرؤها modlet، ووحدة NixOS.
---

يقرأ modlet إعداداته من متغيرات البيئة. القيمة التي لا يستطيع استخدامها تمنعه من الإقلاع، مع ذكر السبب، بدلًا من أن يعمل بقيمة افتراضية لم تخترها.

| المتغير                  | القيمة الافتراضية                                                    | الوصف                                                                                                         |
| ------------------------ | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | نص الاتصال بـ PostgreSQL. يرحّل modlet المخطط عند الإقلاع.                                                     |
| `ENCRYPTION_KEY` | | مطلوب. 32 بايتًا عشوائيًا بترميز base64، مثل ناتج `openssl rand -base64 32`، تشفّر مفاتيح واجهات المزوّدين في قاعدة البيانات. احتفظ به: إن تغيّر، فاضبط `api_key` لكل مزوّد من جديد. |
| `PORT`                   | `8080`                                                               | المنفذ الذي تستمع عليه الواجهة، من 1 إلى 65535.                                                               |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | هل تحصل البلاغات على [الحماية من حقن التعليمات](reports.md#الحماية-من-حقن-التعليمات) حين لا يحدّد ذلك تسجيلها ولا ملف إعدادها. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | المهلة التي تُمنح لعمليات الإشراف الجارية لتنتهي حين يتوقف modlet، بصيغة مدة Go مثل `60s` أو `2m`.               |
| `SWEEP_INTERVAL`         | `1m`                                                                 | كم مرة يبحث modlet عن البلاغات التي تُخلّي عن الإشراف عليها ويعلّمها `failed`، بصيغة مدة Go مثل `1m`. |

## الإيقاف

عند تلقّي `SIGINT` أو `SIGTERM`، يتوقف modlet عن قبول الطلبات، وينهي المفتوحة منها، ويمنح عمليات الإشراف الجارية `JOB_GRACE_PERIOD` لتنتهي. ما يبقى قيد التشغيل حينها يُلغى ويُعاد عند الإقلاع التالي. وإشارة ثانية توقفه فورًا.

## على NixOS

يوفّر الـ flake وحدة NixOS تشغّل modlet كخدمة systemd:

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

| الخيار                 | يضبط                     |
| ---------------------- | ------------------------ |
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` ملف بيئة يحتوي `DATABASE_URL` و`ENCRYPTION_KEY`. يحمّله systemd عند بدء الخدمة، فلا يمرّ أبدًا عبر Nix store، ويعمل مع مديري الأسرار مثل sops-nix. وتضع الوحدة أيضًا `modlet` في `PATH` النظام، من أجل [`modlet token create`](authentication.md).
