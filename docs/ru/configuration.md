---
title: Настройка
description: Переменные окружения, которые читает modlet, и модуль NixOS.
---

modlet берёт параметры из переменных окружения. Значение, которое он не может использовать, не даёт ему запуститься, и он сообщает причину, вместо того чтобы работать со значением по умолчанию, которое вы не выбирали.

| Переменная               | По умолчанию                                                         | Описание                                                                                                                         |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Строка подключения к PostgreSQL. modlet мигрирует схему при запуске.                                                             |
| `ENCRYPTION_KEY` | | Обязательна. 32 случайных байта в base64, например вывод `openssl rand -base64 32`, которыми шифруются ключи API провайдеров в базе данных. Сохраните её: если она изменится, задайте `api_key` каждого провайдера заново. |
| `PORT`                   | `8080`                                                               | Порт, который слушает API, от 1 до 65535.                                                                                        |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | Включать ли [защиту от prompt injection](reports.md#защита-от-prompt-injection), если ни регистрация жалобы, ни её профиль этого не задают. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | Сколько времени дать идущим модерациям на завершение при остановке modlet, в формате длительности Go, например `60s` или `2m`.   |
| `SWEEP_INTERVAL`         | `1m`                                                                 | Как часто modlet ищет жалобы, модерацию которых бросили, и помечает их `failed`, в формате длительности Go, например `1m`. |

## Остановка

Получив `SIGINT` или `SIGTERM`, modlet перестаёт принимать запросы, завершает открытые и даёт идущим модерациям `JOB_GRACE_PERIOD` на завершение. Те, что к этому моменту ещё работают, отменяются и повторяются при следующем запуске. Второй сигнал останавливает его сразу.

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` — файл окружения с `DATABASE_URL` и `ENCRYPTION_KEY`. systemd загружает его при запуске службы, поэтому он никогда не попадает в Nix store и работает с менеджерами секретов вроде sops-nix. Модуль также добавляет `modlet` в системный `PATH` для [`modlet token create`](authentication.md).
