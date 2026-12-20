---
title: 配置
description: modlet 读取的配置文件和环境变量，以及 NixOS 模块。
---

modlet 从配置文件 `modlet.toml` 和环境变量读取设置，环境变量会覆盖文件中的键。遇到无法使用的值或不认识的键时，它会拒绝启动并说明原因，而不是用你没有选择的默认值运行。

| 变量                     | 键 | 默认值                                                               | 说明                                                                                   |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL 连接字符串。modlet 在启动时迁移数据库结构。                                 |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | 必填。32 个随机字节的 base64，例如 `openssl rand -base64 32` 的输出，用于在数据库中加密提供方的 API 密钥。请妥善保留：如果它改变，需要重新设置每个提供方的 `api_key`。 |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | API 监听的端口，范围 1 到 65535。                                                      |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | 内置提示词 | 注册和配置档案都未提供系统提示词时，举报所用的系统提示词。 也可以通过 [API](#通过-api-修改设置) 修改。 |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | 当举报的提交和配置档案都没有指定时，是否启用[提示词注入防护](reports.md#提示词注入防护)。 也可以通过 [API](#通过-api-修改设置) 修改。 |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | modlet 停止时，留给正在进行的审核完成的时间，使用 Go 的时长格式，例如 `60s` 或 `2m`。  |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | modlet 多久查找一次被放弃审核的举报并将其标记为 `failed`，使用 Go 的时长格式，例如 `1m`。 |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | 最新审查为 `positive` 的举报保留的天数，取值 0 到 3650；`0` 表示永久保留。参见[保留期限](reports.md#保留期限)。也可以通过 [API](#通过-api-修改设置) 修改。 |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | 同上，适用于最新审查为 `negative` 的举报。 |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | 同上，适用于最新审查为 `inconclusive` 的举报。 |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | 同上，适用于没有审查的 `failed` 和 `canceled` 举报。 |

## 配置文件

modlet 依次在工作目录、`$XDG_CONFIG_HOME/modlet/`、`~/.config/modlet/` 和 `/etc/modlet/` 中查找 `modlet.toml`，读取找到的第一个；`MODLET_CONFIG_FILE` 可以改为指定另一个文件。所有键都是可选的：

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

仓库中的 `modlet.example.toml` 列出了所有键及其默认值。数据库 URL 等机密请放在环境变量中，而不是文件里。

## 通过 API 修改设置

`moderation.default_system_prompt` 和 `moderation.prompt_injection_guard` 也可以在 modlet 运行时通过 `GET` 和 `PATCH /system/settings` 修改：

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "你负责审核一个烹饪论坛。…" } }'
```

`GET` 会显示每项设置的 `value` 以及是否 `locked`。由配置文件或环境变量设置的项会被锁定：修改它会返回 `409 Conflict` 且不做任何更改，这样声明式部署仍是唯一的事实来源。举报在注册时采用这些设置，前提是注册和配置档案都没有提供自己的值；已注册的举报保留原有设置。

[保留期限](reports.md#保留期限)以同样的方式修改，放在 `retention` 下，例如 `{ "retention": { "negative_days": 30 } }`，从下一次每小时一次的运行起生效。

## 停止

收到 `SIGINT` 或 `SIGTERM` 后，modlet 停止接受请求，处理完已建立的请求，并给正在进行的审核 `MODLET_JOB_GRACE_PERIOD` 的时间完成。届时仍在运行的审核会被取消，在下次启动时重试。再收到一次信号会立即停止。

## 在 NixOS 上

flake 提供了一个 NixOS 模块，将 modlet 作为 systemd 服务运行：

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

| 选项                   | 设置的变量               |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | `modlet.toml` 的其他键 |

`settings` 会把其他选项没有涵盖的键写入服务读取的 `modlet.toml`，例如 `settings.database.url = "…"`。该文件会进入 Nix store，因此机密应放在 `secretsFile` 中。

`promptInjectionGuard` 默认为 null，即把防护交给 API 决定；你设置的任何选项或 `settings` 键都会锁定对应的设置。

`secretsFile` 是一个包含 `MODLET_DATABASE_URL` 和 `MODLET_ENCRYPTION_KEY` 的环境文件。systemd 在服务启动时加载它，因此它不会经过 Nix store，并且可以配合 sops-nix 等密钥管理工具使用。该模块还会把 `modlet` 加入系统的 `PATH`，以便运行 [`modlet token create`](authentication.md)。
