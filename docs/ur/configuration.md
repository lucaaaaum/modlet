---
title: کنفیگریشن
description: modlet کون سی کنفیگریشن فائل اور انوائرنمنٹ ویری ایبلز پڑھتا ہے، اور NixOS ماڈیول۔
---

modlet اپنی ترتیبات ایک کنفیگریشن فائل، `modlet.toml`، اور انوائرنمنٹ ویری ایبلز سے پڑھتا ہے، جو فائل کی کلیدوں پر فوقیت رکھتے ہیں۔ جس قدر کو وہ استعمال نہیں کر سکتا، یا جس کلید کو وہ نہیں جانتا، وہ اسے وجہ بتا کر شروع ہونے سے روک دیتی ہے، بجائے اس کے کہ وہ کسی ایسے ڈیفالٹ کے ساتھ چلے جو آپ نے نہیں چنا۔

| ویری ایبل                | کلید | ڈیفالٹ                                                               | تفصیل                                                                                                     |
| ------------------------ | --- | -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL کنکشن اسٹرنگ۔ شروع ہوتے وقت modlet اسکیما مائیگریٹ کرتا ہے۔                                       |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | لازمی۔ base64 میں 32 رینڈم بائٹس، جیسے `openssl rand -base64 32` کا آؤٹ پٹ، جو ڈیٹابیس میں پرووائیڈرز کی API کلیدیں انکرپٹ کرتے ہیں۔ اسے محفوظ رکھیں: اگر یہ بدلے تو ہر پرووائیڈر کی `api_key` دوبارہ سیٹ کریں۔ |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | وہ پورٹ جس پر API سنتا ہے، 1 سے 65535 تک۔                                                                  |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | جب نہ رپورٹ کا اندراج اور نہ اس کا پروفائل یہ طے کرے، تو رپورٹوں کو [پرامپٹ انجیکشن سے تحفظ](reports.md#پرامپٹ-انجیکشن-سے-تحفظ) ملے یا نہیں۔ |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | modlet کے رکنے پر جاری نگرانیوں کو مکمل ہونے کے لیے کتنا وقت ملے، Go مدت کی شکل میں، جیسے `60s` یا `2m`۔     |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | modlet کتنی بار ان رپورٹس کو تلاش کر کے `failed` نشان زد کرے جن کی نگرانی چھوڑ دی گئی، Go مدت کی شکل میں، جیسے `1m`۔ |

## کنفیگریشن فائل

modlet `modlet.toml` کو ورکنگ ڈائریکٹری میں، پھر `$XDG_CONFIG_HOME/modlet/`، `~/.config/modlet/` اور `/etc/modlet/` میں ڈھونڈتا ہے، اور جو پہلی ملے اسے پڑھتا ہے؛ `MODLET_CONFIG_FILE` ان کی جگہ کوئی اور فائل بتاتا ہے۔ ہر کلید اختیاری ہے:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

ریپوزٹری کی `modlet.example.toml` ہر کلید کو اس کے ڈیفالٹ کے ساتھ درج کرتی ہے۔ ڈیٹابیس URL جیسے راز فائل کے بجائے انوائرنمنٹ میں رکھیں۔

## رکنا

`SIGINT` یا `SIGTERM` ملنے پر modlet نئی درخواستیں لینا بند کر دیتا ہے، کھلی درخواستیں مکمل کرتا ہے، اور جاری نگرانیوں کو مکمل ہونے کے لیے `MODLET_JOB_GRACE_PERIOD` دیتا ہے۔ تب بھی چلتی نگرانیاں منسوخ ہو جاتی ہیں اور اگلی بار شروع ہونے پر دوبارہ چلتی ہیں۔ دوسرا سگنل اسے فوراً روک دیتا ہے۔

## NixOS پر

flake ایک NixOS ماڈیول دیتا ہے جو modlet کو systemd سروس کے طور پر چلاتا ہے:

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

| آپشن                   | سیٹ کرتا ہے              |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | `modlet.toml` کی باقی کلیدیں |

`settings` ان کلیدوں کو، جنہیں باقی آپشنز نہیں ڈھانپتے، اس `modlet.toml` میں لکھتا ہے جو سروس پڑھتی ہے، جیسے `settings.database.url = "…"`۔ یہ فائل Nix store میں جاتی ہے، اس لیے راز `secretsFile` میں رکھیں۔

`secretsFile` ایک انوائرنمنٹ فائل ہے جس میں `MODLET_DATABASE_URL` اور `MODLET_ENCRYPTION_KEY` ہے۔ سروس شروع ہونے پر systemd اسے لوڈ کرتا ہے، اس لیے وہ کبھی Nix store سے نہیں گزرتی، اور sops-nix جیسے سیکرٹ مینیجرز کے ساتھ کام کرتی ہے۔ ماڈیول `modlet` کو سسٹم کے `PATH` میں بھی رکھتا ہے، [`modlet token create`](authentication.md) کے لیے۔
