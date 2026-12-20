---
title: Настройка
description: Файл конфигурации и переменные окружения, которые читает modlet, и модуль NixOS.
---

modlet берёт параметры из файла конфигурации `modlet.toml` и из переменных окружения, которые переопределяют ключи файла. Значение, которое он не может использовать, или незнакомый ключ не дают ему запуститься, и он сообщает причину, вместо того чтобы работать со значением по умолчанию, которое вы не выбирали.

| Переменная               | Ключ | По умолчанию                                                         | Описание                                                                                                                         |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Строка подключения к PostgreSQL. modlet мигрирует схему при запуске.                                                             |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | Обязательна. 32 случайных байта в base64, например вывод `openssl rand -base64 32`, которыми шифруются ключи API провайдеров в базе данных. Сохраните её: если она изменится, задайте `api_key` каждого провайдера заново. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | Порт, который слушает API, от 1 до 65535.                                                                                        |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | встроенный промпт | Системный промпт жалоб, для которых ни регистрация, ни профиль его не задают. Меняется также через [API](#изменение-настроек-через-api). |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Включать ли [защиту от prompt injection](reports.md#защита-от-prompt-injection), если ни регистрация жалобы, ни её профиль этого не задают. Меняется также через [API](#изменение-настроек-через-api). |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | Сколько времени дать идущим модерациям на завершение при остановке modlet, в формате длительности Go, например `60s` или `2m`.   |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | Как часто modlet ищет жалобы, модерацию которых бросили, и помечает их `failed`, в формате длительности Go, например `1m`. |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | Сколько дней хранятся жалобы, последний вердикт которых — `positive`, от 0 до 3650; `0` — хранить всегда. См. [хранение](reports.md#хранение). Меняется также через [API](#изменение-настроек-через-api). |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | То же для жалоб, последний вердикт которых — `negative`. |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | То же для жалоб, последний вердикт которых — `inconclusive`. |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | То же для жалоб `failed` и `canceled`, у которых нет вердикта. |

## Файл конфигурации

modlet ищет `modlet.toml` в рабочем каталоге, затем в `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` и `/etc/modlet/` и читает первый найденный; `MODLET_CONFIG_FILE` указывает вместо них другой файл. Все ключи необязательны:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

В `modlet.example.toml` в репозитории перечислены все ключи со значениями по умолчанию. Секреты, например URL базы данных, держите в окружении, а не в файле.

## Изменение настроек через API

`moderation.default_system_prompt` и `moderation.prompt_injection_guard` можно менять и во время работы modlet, через `GET` и `PATCH /system/settings`:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "Вы модерируете кулинарный форум. …" } }'
```

`GET` показывает каждую настройку с её `value` и тем, `locked` ли она. Настройка, заданная файлом конфигурации или окружением, заблокирована: попытка её изменить возвращает `409 Conflict` и ничего не меняет, чтобы декларативное развёртывание оставалось источником истины. Жалоба берёт эти настройки при регистрации, если ни регистрация, ни профиль не задают свои; уже зарегистрированные жалобы сохраняют свои.

Сроки [хранения](reports.md#хранение) меняются так же, в `retention`, например `{ "retention": { "negative_days": 30 } }`, и действуют со следующего запуска, который происходит раз в час.

## Остановка

Получив `SIGINT` или `SIGTERM`, modlet перестаёт принимать запросы, завершает открытые и даёт идущим модерациям `MODLET_JOB_GRACE_PERIOD` на завершение. Те, что к этому моменту ещё работают, отменяются и повторяются при следующем запуске. Второй сигнал останавливает его сразу.

## В NixOS

Flake предоставляет модуль NixOS, который запускает modlet как службу systemd:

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

| Опция                  | Задаёт                   |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | Остальные ключи `modlet.toml` |

`settings` записывает ключи, которые не покрывают другие опции, в `modlet.toml`, который читает сервис, например `settings.database.url = "…"`. Этот файл попадает в Nix store, поэтому секретам место в `secretsFile`.

`promptInjectionGuard` по умолчанию null, и защита остаётся за API; любая заданная вами опция или ключ `settings` блокирует свою настройку.

`secretsFile` — файл окружения с `MODLET_DATABASE_URL` и `MODLET_ENCRYPTION_KEY`. systemd загружает его при запуске службы, поэтому он никогда не попадает в Nix store и работает с менеджерами секретов вроде sops-nix. Модуль также добавляет `modlet` в системный `PATH` для [`modlet token create`](authentication.md).
