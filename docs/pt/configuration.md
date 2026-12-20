---
title: Configuração
description: O arquivo de configuração e as variáveis de ambiente que o modlet lê, e o módulo do NixOS.
---

O modlet lê as suas opções de um arquivo de configuração, o `modlet.toml`, e de variáveis de ambiente, que substituem as chaves do arquivo. Um valor que ele não consegue usar, ou uma chave que ele não conhece, o impede de iniciar, com o motivo, em vez de rodar com um padrão que você não escolheu.

| Variável                 | Chave | Padrão                                                               | Descrição                                                                                                                        |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | String de conexão do PostgreSQL. O modlet migra o schema ao iniciar.                                                             |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | Obrigatória. 32 bytes aleatórios em base64, como a saída de `openssl rand -base64 32`, que criptografam as chaves de API dos providers no banco. Guarde-a: se ela mudar, defina de novo a `api_key` de cada provider. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | Porta em que a API escuta, de 1 a 65535.                                                                                         |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | prompt embutido | O system prompt dos reports cujo registro e perfil não dão nenhum. Também muda pela [API](#alterando-configurações-pela-api). |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Se os reports recebem a [proteção contra prompt injection](reports.md#a-proteção-contra-prompt-injection) quando nem o registro nem o perfil escolhem. Também muda pela [API](#alterando-configurações-pela-api). |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | Quanto tempo as moderações em andamento têm para terminar quando o modlet para, como uma duração Go, por exemplo `60s` ou `2m`.  |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | De quanto em quanto tempo o modlet procura reports cuja moderação foi abandonada e os marca como `failed`, como uma duração Go, por exemplo `1m`. |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | Dias que os reports cujo review mais recente é `positive` são guardados, de 0 a 3650; `0` os guarda para sempre. Veja [retenção](reports.md#retenção). Também muda pela [API](#alterando-configurações-pela-api). |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | O mesmo, para reports cujo review mais recente é `negative`. |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | O mesmo, para reports cujo review mais recente é `inconclusive`. |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | O mesmo, para reports `failed` e `canceled`, que não têm review. |

## O arquivo de configuração

O modlet procura o `modlet.toml` no diretório atual, depois em `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` e `/etc/modlet/`, e lê o primeiro que encontrar; a `MODLET_CONFIG_FILE` aponta outro no lugar deles. Toda chave é opcional:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

O `modlet.example.toml` do repositório lista todas as chaves com os seus padrões. Guarde segredos como a URL do banco no ambiente, e não no arquivo.

## Alterando configurações pela API

`moderation.default_system_prompt` e `moderation.prompt_injection_guard` também podem mudar com o modlet rodando, por `GET` e `PATCH /system/settings`:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "Você modera um fórum de culinária. …" } }'
```

O `GET` mostra cada configuração com o seu `value` e se ela está `locked`. Uma configuração definida pelo arquivo de configuração ou pelo ambiente fica travada: alterá-la responde `409 Conflict` e não muda nada, para que uma implantação declarativa continue sendo a fonte da verdade. Um report pega essas configurações quando é registrado, se nem o registro nem o perfil dão as suas; reports já registrados mantêm as deles.

Os períodos de [retenção](reports.md#retenção) mudam do mesmo jeito, em `retention`, como em `{ "retention": { "negative_days": 30 } }`, e valem a partir da próxima execução, que acontece de hora em hora.

## Parando

Ao receber `SIGINT` ou `SIGTERM`, o modlet para de aceitar requisições, termina as que estão abertas e dá às moderações em andamento `MODLET_JOB_GRACE_PERIOD` para terminar. As que ainda estiverem rodando são canceladas e tentadas de novo no próximo início. Um segundo sinal o para na hora.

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
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | As outras chaves do `modlet.toml` |

`settings` escreve as chaves que as outras opções não cobrem no `modlet.toml` que o serviço lê, como em `settings.database.url = "…"`. Esse arquivo vai para a Nix store, então segredos ficam no `secretsFile`.

`promptInjectionGuard` é null por padrão, o que deixa a proteção com a API; qualquer opção ou chave de `settings` que você definir trava a configuração correspondente.

`secretsFile` é um arquivo de ambiente com a `MODLET_DATABASE_URL` e a `MODLET_ENCRYPTION_KEY`. O systemd o carrega quando o serviço inicia, então ele nunca passa pela Nix store, e funciona com gerenciadores de segredos como o sops-nix. O módulo também coloca o `modlet` no `PATH` do sistema, para o [`modlet token create`](authentication.md).
