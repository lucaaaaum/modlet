---
title: الإعدادات
description: ملف الإعدادات ومتغيرات البيئة التي يقرؤها modlet، ووحدة NixOS.
---

يقرأ modlet إعداداته من ملف إعدادات، `modlet.toml`، ومن متغيرات البيئة التي تتقدّم على مفاتيح الملف. القيمة التي لا يستطيع استخدامها، أو المفتاح الذي لا يعرفه، يمنعه من الإقلاع مع ذكر السبب، بدلًا من أن يعمل بقيمة افتراضية لم تخترها.

| المتغير                  | المفتاح | القيمة الافتراضية                                                    | الوصف                                                                                                         |
| ------------------------ | --- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | نص الاتصال بـ PostgreSQL. يرحّل modlet المخطط عند الإقلاع.                                                     |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | مطلوب. 32 بايتًا عشوائيًا بترميز base64، مثل ناتج `openssl rand -base64 32`، تشفّر مفاتيح واجهات المزوّدين في قاعدة البيانات. احتفظ به: إن تغيّر، فاضبط `api_key` لكل مزوّد من جديد. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | المنفذ الذي تستمع عليه الواجهة، من 1 إلى 65535.                                                               |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | تعليمات مضمّنة | تعليمات النظام للبلاغات التي لا يعطي تسجيلها ولا ملف إعدادها أيًّا منها. تتغيّر أيضًا عبر [الواجهة](#تغيير-الإعدادات-عبر-الواجهة). |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | هل تحصل البلاغات على [الحماية من حقن التعليمات](reports.md#الحماية-من-حقن-التعليمات) حين لا يحدّد ذلك تسجيلها ولا ملف إعدادها. تتغيّر أيضًا عبر [الواجهة](#تغيير-الإعدادات-عبر-الواجهة). |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | المهلة التي تُمنح لعمليات الإشراف الجارية لتنتهي حين يتوقف modlet، بصيغة مدة Go مثل `60s` أو `2m`.               |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | كم مرة يبحث modlet عن البلاغات التي تُخلّي عن الإشراف عليها ويعلّمها `failed`، بصيغة مدة Go مثل `1m`. |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | عدد الأيام التي تُحفظ فيها البلاغات التي آخر مراجعة لها `positive`، من 0 إلى 3650؛ و`0` يحفظها إلى الأبد. انظر [مدة الاحتفاظ](reports.md#مدة-الاحتفاظ). وتتغير أيضًا عبر [الواجهة](#تغيير-الإعدادات-عبر-الواجهة). |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | كذلك، للبلاغات التي آخر مراجعة لها `negative`. |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | كذلك، للبلاغات التي آخر مراجعة لها `inconclusive`. |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | كذلك، للبلاغات `failed` و`canceled`، التي لا مراجعة لها. |

## ملف الإعدادات

يبحث modlet عن `modlet.toml` في مجلد العمل، ثم في `$XDG_CONFIG_HOME/modlet/` و`~/.config/modlet/` و`/etc/modlet/`، ويقرأ أول ملف يجده؛ ويحدّد `MODLET_CONFIG_FILE` ملفًا آخر بدلًا منها. كل المفاتيح اختيارية:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

يسرد `modlet.example.toml` في المستودع كل المفاتيح مع قيمها الافتراضية. احفظ الأسرار، مثل عنوان قاعدة البيانات، في البيئة لا في الملف.

## تغيير الإعدادات عبر الواجهة

يمكن أيضًا تغيير `moderation.default_system_prompt` و`moderation.prompt_injection_guard` أثناء عمل modlet، عبر `GET` و`PATCH /system/settings`:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "أنت تشرف على منتدى للطبخ. …" } }'
```

يعرض `GET` كل إعداد مع `value` الخاصة به وما إذا كان `locked`. الإعداد الذي يضبطه ملف الإعدادات أو البيئة يكون مقفلًا: تغييره يعيد `409 Conflict` ولا يغيّر شيئًا، كي يبقى النشر التصريحي مصدر الحقيقة. يأخذ البلاغ هذه الإعدادات عند تسجيله، إن لم يعطِ تسجيله ولا ملف إعداده قيمهما الخاصة؛ وتحتفظ البلاغات المسجّلة سابقًا بقيمها.

تتغير [مدد الاحتفاظ](reports.md#مدة-الاحتفاظ) بالطريقة نفسها، تحت `retention`، كما في `{ "retention": { "negative_days": 30 } }`، وتسري من التشغيل التالي الذي يجري كل ساعة.

## الإيقاف

عند تلقّي `SIGINT` أو `SIGTERM`، يتوقف modlet عن قبول الطلبات، وينهي المفتوحة منها، ويمنح عمليات الإشراف الجارية `MODLET_JOB_GRACE_PERIOD` لتنتهي. ما يبقى قيد التشغيل حينها يُلغى ويُعاد عند الإقلاع التالي. وإشارة ثانية توقفه فورًا.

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
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | بقية مفاتيح `modlet.toml` |

يكتب `settings` المفاتيح التي لا تغطيها الخيارات الأخرى في `modlet.toml` الذي تقرؤه الخدمة، مثل `settings.database.url = "…"`. يذهب هذا الملف إلى Nix store، لذا مكان الأسرار هو `secretsFile`.

قيمة `promptInjectionGuard` الافتراضية null، فتُترك الحماية للواجهة؛ وأي خيار أو مفتاح في `settings` تضبطه يقفل الإعداد المقابل له.

`secretsFile` ملف بيئة يحتوي `MODLET_DATABASE_URL` و`MODLET_ENCRYPTION_KEY`. يحمّله systemd عند بدء الخدمة، فلا يمرّ أبدًا عبر Nix store، ويعمل مع مديري الأسرار مثل sops-nix. وتضع الوحدة أيضًا `modlet` في `PATH` النظام، من أجل [`modlet token create`](authentication.md).
