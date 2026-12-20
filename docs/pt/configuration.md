---
title: Configuração
description: As variáveis de ambiente que o modlet lê, e o módulo do NixOS.
---

O modlet lê as suas opções de variáveis de ambiente. Um valor que ele não consegue usar o impede de iniciar, com o motivo, em vez de rodar com um padrão que você não escolheu.

| Variável                 | Padrão                                                               | Descrição                                                                                                                        |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | String de conexão do PostgreSQL. O modlet migra o schema ao iniciar.                                                             |
| `ENCRYPTION_KEY` | | Obrigatória. 32 bytes aleatórios em base64, como a saída de `openssl rand -base64 32`, que criptografam as chaves de API dos providers no banco. Guarde-a: se ela mudar, defina de novo a `api_key` de cada provider. |
| `PORT`                   | `8080`                                                               | Porta em que a API escuta, de 1 a 65535.                                                                                         |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | Se os reports recebem a [proteção contra prompt injection](reports.md#a-proteção-contra-prompt-injection) quando nem o registro nem o perfil escolhem. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | Quanto tempo as moderações em andamento têm para terminar quando o modlet para, como uma duração Go, por exemplo `60s` ou `2m`.  |
| `SWEEP_INTERVAL`         | `1m`                                                                 | De quanto em quanto tempo o modlet procura reports cuja moderação foi abandonada e os marca como `failed`, como uma duração Go, por exemplo `1m`. |

## Parando

Ao receber `SIGINT` ou `SIGTERM`, o modlet para de aceitar requisições, termina as que estão abertas e dá às moderações em andamento `JOB_GRACE_PERIOD` para terminar. As que ainda estiverem rodando são canceladas e tentadas de novo no próximo início. Um segundo sinal o para na hora.

## No NixOS

O flake expõe um módulo do NixOS que roda o modlet como um serviço do systemd:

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

| Opção                  | Define                   |
| ---------------------- | ------------------------ |
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` é um arquivo de ambiente com a `DATABASE_URL` e a `ENCRYPTION_KEY`. O systemd o carrega quando o serviço inicia, então ele nunca passa pela Nix store, e funciona com gerenciadores de segredos como o sops-nix. O módulo também coloca o `modlet` no `PATH` do sistema, para o [`modlet token create`](authentication.md).
