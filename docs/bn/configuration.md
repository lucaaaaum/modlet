---
title: কনফিগারেশন
description: modlet যে কনফিগারেশন ফাইল ও এনভায়রনমেন্ট ভেরিয়েবলগুলো পড়ে, এবং NixOS মডিউল।
---

modlet তার সেটিং একটি কনফিগারেশন ফাইল, `modlet.toml`, এবং এনভায়রনমেন্ট ভেরিয়েবল থেকে পড়ে, যেগুলো ফাইলের কী-কে ছাপিয়ে যায়। যে মান সে ব্যবহার করতে পারে না, বা যে কী সে চেনে না, সেটি কারণসহ তাকে চালু হতে দেয় না, আপনার না বেছে নেওয়া কোনো ডিফল্টে চলার বদলে।

| ভেরিয়েবল                 | কী | ডিফল্ট                                                               | বিবরণ                                                                                                                  |
| ------------------------ | --- | -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL সংযোগ স্ট্রিং। চালু হওয়ার সময় modlet স্কিমা মাইগ্রেট করে।                                                    |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | আবশ্যক। base64-এ 32টি র‍্যান্ডম বাইট, যেমন `openssl rand -base64 32`-এর আউটপুট, যা ডেটাবেসে প্রোভাইডারদের API কী এনক্রিপ্ট করে। এটি রেখে দিন: এটি বদলালে প্রতিটি প্রোভাইডারের `api_key` আবার সেট করুন। |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | যে পোর্টে API শোনে, 1 থেকে 65535।                                                                                        |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | বিল্ট-ইন প্রম্পট | যেসব রিপোর্টের জমা ও প্রোফাইল কোনোটিই দেয় না, তাদের সিস্টেম প্রম্পট। [API](#api-দিয়ে-সেটিং-বদলানো) দিয়েও বদলায়। |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | রিপোর্টের নিবন্ধন বা প্রোফাইল কোনোটিই বেছে না নিলে রিপোর্ট [প্রম্পট ইনজেকশন সুরক্ষা](reports.md#প্রম্পট-ইনজেকশন-সুরক্ষা) পাবে কি না। [API](#api-দিয়ে-সেটিং-বদলানো) দিয়েও বদলায়। |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | modlet থামার সময় চলমান মডারেশনগুলো শেষ করতে কতক্ষণ পাবে, Go সময়কাল হিসেবে, যেমন `60s` বা `2m`।                           |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | modlet কত পরপর সেই রিপোর্টগুলো খুঁজে `failed` চিহ্নিত করবে যাদের মডারেশন ছেড়ে দেওয়া হয়েছে, Go সময়কাল হিসেবে, যেমন `1m`। |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | যেসব রিপোর্টের সর্বশেষ পর্যালোচনা `positive`, সেগুলো কত দিন রাখা হয়, 0 থেকে 3650; `0` সেগুলো চিরকাল রাখে। দেখুন [সংরক্ষণের মেয়াদ](reports.md#সংরক্ষণের-মেয়াদ)। [API](#api-দিয়ে-সেটিং-বদলানো) দিয়েও বদলায়। |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | একই, যেসব রিপোর্টের সর্বশেষ পর্যালোচনা `negative` তাদের জন্য। |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | একই, যেসব রিপোর্টের সর্বশেষ পর্যালোচনা `inconclusive` তাদের জন্য। |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | একই, `failed` ও `canceled` রিপোর্টের জন্য, যাদের কোনো পর্যালোচনা নেই। |

## কনফিগারেশন ফাইল

modlet প্রথমে ওয়ার্কিং ডিরেক্টরিতে, তারপর `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` ও `/etc/modlet/`-এ `modlet.toml` খোঁজে, এবং প্রথম যেটি পায় সেটি পড়ে; `MODLET_CONFIG_FILE` তার বদলে অন্য একটি ফাইল দেখায়। প্রতিটি কী ঐচ্ছিক:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

রিপোজিটরির `modlet.example.toml` প্রতিটি কী তার ডিফল্টসহ তালিকা করে। ডেটাবেস URL-এর মতো গোপন তথ্য ফাইলে নয়, এনভায়রনমেন্টে রাখুন।

## API দিয়ে সেটিং বদলানো

`moderation.default_system_prompt` ও `moderation.prompt_injection_guard` modlet চলাকালীনও `GET` ও `PATCH /system/settings` দিয়ে বদলানো যায়:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "আপনি একটি রান্নার ফোরাম মডারেট করেন। …" } }'
```

`GET` প্রতিটি সেটিং তার `value` সহ দেখায়, আর সেটি `locked` কি না। কনফিগারেশন ফাইল বা এনভায়রনমেন্ট যে সেটিং ঠিক করে তা লক থাকে: সেটি বদলালে `409 Conflict` আসে এবং কিছুই বদলায় না, যাতে ডিক্লারেটিভ ডিপ্লয়মেন্টই সত্যের উৎস থাকে। জমা হওয়ার সময় রিপোর্ট এই সেটিং নেয়, যদি তার জমা বা প্রোফাইল কোনোটিই নিজেরটা না দেয়; আগে জমা হওয়া রিপোর্ট নিজেদেরটা রাখে।

[সংরক্ষণের মেয়াদ](reports.md#সংরক্ষণের-মেয়াদ) একইভাবে বদলায়, `retention`-এর ভেতরে, যেমন `{ "retention": { "negative_days": 30 } }`, এবং প্রতি ঘণ্টার পরের চালনা থেকে কার্যকর হয়।

## থামা

`SIGINT` বা `SIGTERM` পেলে modlet নতুন অনুরোধ নেওয়া বন্ধ করে, খোলা অনুরোধগুলো শেষ করে, এবং চলমান মডারেশনগুলোকে শেষ করতে `MODLET_JOB_GRACE_PERIOD` দেয়। তখনও যেগুলো চলছে, সেগুলো বাতিল হয় এবং পরের বার চালু হলে আবার চেষ্টা করা হয়। দ্বিতীয় সিগন্যাল তাকে সঙ্গে সঙ্গে থামিয়ে দেয়।

## NixOS-এ

flake একটি NixOS মডিউল দেয় যা modlet-কে systemd সার্ভিস হিসেবে চালায়:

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

| অপশন                   | সেট করে                  |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | `modlet.toml`-এর বাকি কী |

`settings` অন্য বিকল্পগুলো যে কী ঢাকে না সেগুলো সার্ভিস যে `modlet.toml` পড়ে তাতে লেখে, যেমন `settings.database.url = "…"`। ফাইলটি Nix store-এ যায়, তাই গোপন তথ্য `secretsFile`-এ রাখুন।

`promptInjectionGuard` ডিফল্টভাবে null, যা সুরক্ষার সিদ্ধান্ত API-এর হাতে ছাড়ে; আপনি যে বিকল্প বা `settings` কী সেট করেন, তা তার সেটিং লক করে।

`secretsFile` হলো `MODLET_DATABASE_URL` ও `MODLET_ENCRYPTION_KEY` থাকা একটি এনভায়রনমেন্ট ফাইল। সার্ভিস চালু হলে systemd এটি লোড করে, তাই এটি কখনো Nix store দিয়ে যায় না, এবং sops-nix-এর মতো সিক্রেট ম্যানেজারের সঙ্গে কাজ করে। মডিউলটি `modlet`-কে সিস্টেমের `PATH`-এও রাখে, [`modlet token create`](authentication.md)-এর জন্য।
