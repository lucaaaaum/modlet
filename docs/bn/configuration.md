---
title: কনফিগারেশন
description: modlet যে এনভায়রনমেন্ট ভেরিয়েবলগুলো পড়ে, এবং NixOS মডিউল।
---

modlet তার সেটিং এনভায়রনমেন্ট ভেরিয়েবল থেকে পড়ে। যে মান সে ব্যবহার করতে পারে না, সেটি কারণসহ তাকে চালু হতে দেয় না, আপনার বেছে না নেওয়া কোনো ডিফল্ট দিয়ে চলার বদলে।

| ভেরিয়েবল                 | ডিফল্ট                                                               | বিবরণ                                                                                                                  |
| ------------------------ | -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL সংযোগ স্ট্রিং। চালু হওয়ার সময় modlet স্কিমা মাইগ্রেট করে।                                                    |
| `ENCRYPTION_KEY` | | আবশ্যক। base64-এ 32টি র‍্যান্ডম বাইট, যেমন `openssl rand -base64 32`-এর আউটপুট, যা ডেটাবেসে প্রোভাইডারদের API কী এনক্রিপ্ট করে। এটি রেখে দিন: এটি বদলালে প্রতিটি প্রোভাইডারের `api_key` আবার সেট করুন। |
| `PORT`                   | `8080`                                                               | যে পোর্টে API শোনে, 1 থেকে 65535।                                                                                        |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | রিপোর্টের নিবন্ধন বা প্রোফাইল কোনোটিই বেছে না নিলে রিপোর্ট [প্রম্পট ইনজেকশন সুরক্ষা](reports.md#প্রম্পট-ইনজেকশন-সুরক্ষা) পাবে কি না। |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | modlet থামার সময় চলমান মডারেশনগুলো শেষ করতে কতক্ষণ পাবে, Go সময়কাল হিসেবে, যেমন `60s` বা `2m`।                           |
| `SWEEP_INTERVAL`         | `1m`                                                                 | modlet কত পরপর সেই রিপোর্টগুলো খুঁজে `failed` চিহ্নিত করবে যাদের মডারেশন ছেড়ে দেওয়া হয়েছে, Go সময়কাল হিসেবে, যেমন `1m`। |

## থামা

`SIGINT` বা `SIGTERM` পেলে modlet নতুন অনুরোধ নেওয়া বন্ধ করে, খোলা অনুরোধগুলো শেষ করে, এবং চলমান মডারেশনগুলোকে শেষ করতে `JOB_GRACE_PERIOD` দেয়। তখনও যেগুলো চলছে, সেগুলো বাতিল হয় এবং পরের বার চালু হলে আবার চেষ্টা করা হয়। দ্বিতীয় সিগন্যাল তাকে সঙ্গে সঙ্গে থামিয়ে দেয়।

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` হলো `DATABASE_URL` ও `ENCRYPTION_KEY` থাকা একটি এনভায়রনমেন্ট ফাইল। সার্ভিস চালু হলে systemd এটি লোড করে, তাই এটি কখনো Nix store দিয়ে যায় না, এবং sops-nix-এর মতো সিক্রেট ম্যানেজারের সঙ্গে কাজ করে। মডিউলটি `modlet`-কে সিস্টেমের `PATH`-এও রাখে, [`modlet token create`](authentication.md)-এর জন্য।
