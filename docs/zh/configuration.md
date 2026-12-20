---
title: 配置
description: modlet 读取的环境变量，以及 NixOS 模块。
---

modlet 从环境变量读取设置。遇到无法使用的值时，它会拒绝启动并说明原因，而不是用你没有选择的默认值运行。

| 变量                     | 默认值                                                               | 说明                                                                                   |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | PostgreSQL 连接字符串。modlet 在启动时迁移数据库结构。                                 |
| `ENCRYPTION_KEY` | | 必填。32 个随机字节的 base64，例如 `openssl rand -base64 32` 的输出，用于在数据库中加密提供方的 API 密钥。请妥善保留：如果它改变，需要重新设置每个提供方的 `api_key`。 |
| `PORT`                   | `8080`                                                               | API 监听的端口，范围 1 到 65535。                                                      |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | 当举报的提交和配置档案都没有指定时，是否启用[提示词注入防护](reports.md#提示词注入防护)。 |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | modlet 停止时，留给正在进行的审核完成的时间，使用 Go 的时长格式，例如 `60s` 或 `2m`。  |
| `SWEEP_INTERVAL`         | `1m`                                                                 | modlet 多久查找一次被放弃审核的举报并将其标记为 `failed`，使用 Go 的时长格式，例如 `1m`。 |

## 停止

收到 `SIGINT` 或 `SIGTERM` 后，modlet 停止接受请求，处理完已建立的请求，并给正在进行的审核 `JOB_GRACE_PERIOD` 的时间完成。届时仍在运行的审核会被取消，在下次启动时重试。再收到一次信号会立即停止。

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` 是一个包含 `DATABASE_URL` 和 `ENCRYPTION_KEY` 的环境文件。systemd 在服务启动时加载它，因此它不会经过 Nix store，并且可以配合 sops-nix 等密钥管理工具使用。该模块还会把 `modlet` 加入系统的 `PATH`，以便运行 [`modlet token create`](authentication.md)。
