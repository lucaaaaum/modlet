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
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Включать ли [защиту от prompt injection](reports.md#защита-от-prompt-injection), если ни регистрация жалобы, ни её профиль этого не задают. |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | Сколько времени дать идущим модерациям на завершение при остановке modlet, в формате длительности Go, например `60s` или `2m`.   |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | Как часто modlet ищет жалобы, модерацию которых бросили, и помечает их `failed`, в формате длительности Go, например `1m`. |

## Файл конфигурации

modlet ищет `modlet.toml` в рабочем каталоге, затем в `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` и `/etc/modlet/` и читает первый найденный; `MODLET_CONFIG_FILE` указывает вместо них другой файл. Все ключи необязательны:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

В `modlet.example.toml` в репозитории перечислены все ключи со значениями по умолчанию. Секреты, например URL базы данных, держите в окружении, а не в файле.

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

`secretsFile` — файл окружения с `MODLET_DATABASE_URL` и `MODLET_ENCRYPTION_KEY`. systemd загружает его при запуске службы, поэтому он никогда не попадает в Nix store и работает с менеджерами секретов вроде sops-nix. Модуль также добавляет `modlet` в системный `PATH` для [`modlet token create`](authentication.md).
