---
title: کنفیگریشن
description: modlet کون سے انوائرنمنٹ ویری ایبلز پڑھتا ہے، اور NixOS ماڈیول۔
---

modlet اپنی ترتیبات انوائرنمنٹ ویری ایبلز سے پڑھتا ہے۔ جس قدر کو وہ استعمال نہیں کر سکتا، وہ اسے وجہ بتا کر شروع ہونے سے روک دیتی ہے، بجائے اس کے کہ وہ کسی ایسے ڈیفالٹ کے ساتھ چلے جو آپ نے نہیں چنا۔

| ویری ایبل                | ڈیفالٹ                                                               | تفصیل                                                                                                     |
| ------------------------ | -------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL کنکشن اسٹرنگ۔ شروع ہوتے وقت modlet اسکیما مائیگریٹ کرتا ہے۔                                       |
| `ENCRYPTION_KEY` | | لازمی۔ base64 میں 32 رینڈم بائٹس، جیسے `openssl rand -base64 32` کا آؤٹ پٹ، جو ڈیٹابیس میں پرووائیڈرز کی API کلیدیں انکرپٹ کرتے ہیں۔ اسے محفوظ رکھیں: اگر یہ بدلے تو ہر پرووائیڈر کی `api_key` دوبارہ سیٹ کریں۔ |
| `PORT`                   | `8080`                                                               | وہ پورٹ جس پر API سنتا ہے، 1 سے 65535 تک۔                                                                  |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | جب نہ رپورٹ کا اندراج اور نہ اس کا پروفائل یہ طے کرے، تو رپورٹوں کو [پرامپٹ انجیکشن سے تحفظ](reports.md#پرامپٹ-انجیکشن-سے-تحفظ) ملے یا نہیں۔ |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | modlet کے رکنے پر جاری نگرانیوں کو مکمل ہونے کے لیے کتنا وقت ملے، Go مدت کی شکل میں، جیسے `60s` یا `2m`۔     |
| `SWEEP_INTERVAL`         | `1m`                                                                 | modlet کتنی بار ان رپورٹس کو تلاش کر کے `failed` نشان زد کرے جن کی نگرانی چھوڑ دی گئی، Go مدت کی شکل میں، جیسے `1m`۔ |

## رکنا

`SIGINT` یا `SIGTERM` ملنے پر modlet نئی درخواستیں لینا بند کر دیتا ہے، کھلی درخواستیں مکمل کرتا ہے، اور جاری نگرانیوں کو مکمل ہونے کے لیے `JOB_GRACE_PERIOD` دیتا ہے۔ تب بھی چلتی نگرانیاں منسوخ ہو جاتی ہیں اور اگلی بار شروع ہونے پر دوبارہ چلتی ہیں۔ دوسرا سگنل اسے فوراً روک دیتا ہے۔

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` ایک انوائرنمنٹ فائل ہے جس میں `DATABASE_URL` اور `ENCRYPTION_KEY` ہے۔ سروس شروع ہونے پر systemd اسے لوڈ کرتا ہے، اس لیے وہ کبھی Nix store سے نہیں گزرتی، اور sops-nix جیسے سیکرٹ مینیجرز کے ساتھ کام کرتی ہے۔ ماڈیول `modlet` کو سسٹم کے `PATH` میں بھی رکھتا ہے، [`modlet token create`](authentication.md) کے لیے۔
