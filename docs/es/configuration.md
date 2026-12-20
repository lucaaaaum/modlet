---
title: Configuración
description: El archivo de configuración y las variables de entorno que lee modlet, y el módulo de NixOS.
---

modlet lee sus ajustes de un archivo de configuración, `modlet.toml`, y de variables de entorno, que reemplazan las claves del archivo. Un valor que no puede usar, o una clave que no conoce, le impide arrancar, indicando el motivo, en lugar de funcionar con un valor por defecto que no elegiste.

| Variable                 | Clave | Por defecto                                                          | Descripción                                                                                                                      |
| ------------------------ | --- | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `MODLET_DATABASE_URL`           | `database.url` | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Cadena de conexión de PostgreSQL. modlet migra el esquema al arrancar.                                                           |
| `MODLET_ENCRYPTION_KEY` | `encryption.key` | | Obligatoria. 32 bytes aleatorios en base64, como la salida de `openssl rand -base64 32`, que cifran las claves de API de los proveedores en la base de datos. Consérvala: si cambia, vuelve a definir la `api_key` de cada proveedor. |
| `MODLET_PORT`                   | `server.port` | `8080`                                                               | Puerto en el que escucha la API, de 1 a 65535.                                                                                   |
| `MODLET_DEFAULT_SYSTEM_PROMPT` | `moderation.default_system_prompt` | prompt integrado | El system prompt de los reportes cuyo registro y perfil no dan ninguno. También cambia por la [API](#cambiar-ajustes-por-la-api). |
| `MODLET_PROMPT_INJECTION_GUARD` | `moderation.prompt_injection_guard` | `true`                                                               | Si los reportes reciben la [protección contra prompt injection](reports.md#la-protección-contra-prompt-injection) cuando ni su registro ni su perfil lo eligen. También cambia por la [API](#cambiar-ajustes-por-la-api). |
| `MODLET_JOB_GRACE_PERIOD`       | `jobs.grace_period` | `60s`                                                                | Cuánto tiempo tienen las moderaciones en curso para terminar cuando modlet se detiene, como duración de Go, por ejemplo `60s` o `2m`. |
| `MODLET_SWEEP_INTERVAL`         | `jobs.sweep_interval` | `1m`                                                                 | Cada cuánto busca modlet los reportes cuya moderación se abandonó y los marca como `failed`, como duración de Go, por ejemplo `1m`. |
| `MODLET_RETENTION_POSITIVE_DAYS` | `retention.positive_days` | `0` | Días que se conservan los reportes cuya revisión más reciente es `positive`, de 0 a 3650; `0` los conserva para siempre. Consulta [retención](reports.md#retención). También cambia por la [API](#cambiar-ajustes-por-la-api). |
| `MODLET_RETENTION_NEGATIVE_DAYS` | `retention.negative_days` | `0` | Lo mismo, para los reportes cuya revisión más reciente es `negative`. |
| `MODLET_RETENTION_INCONCLUSIVE_DAYS` | `retention.inconclusive_days` | `0` | Lo mismo, para los reportes cuya revisión más reciente es `inconclusive`. |
| `MODLET_RETENTION_UNREVIEWED_DAYS` | `retention.unreviewed_days` | `0` | Lo mismo, para los reportes `failed` y `canceled`, que no tienen revisión. |

## El archivo de configuración

modlet busca `modlet.toml` en el directorio de trabajo, luego en `$XDG_CONFIG_HOME/modlet/`, `~/.config/modlet/` y `/etc/modlet/`, y lee el primero que encuentra; `MODLET_CONFIG_FILE` indica otro en su lugar. Todas las claves son opcionales:

```toml
[server]
port = 9000

[jobs]
grace_period = "2m"
```

El `modlet.example.toml` del repositorio lista todas las claves con su valor por defecto. Guarda los secretos, como la URL de la base de datos, en el entorno y no en el archivo.

## Cambiar ajustes por la API

`moderation.default_system_prompt` y `moderation.prompt_injection_guard` también pueden cambiar con modlet en marcha, mediante `GET` y `PATCH /system/settings`:

```sh
curl -X PATCH http://localhost:8080/system/settings -H "Authorization: Bearer $MODLET_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "moderation": { "default_system_prompt": "Moderas un foro de cocina. …" } }'
```

`GET` muestra cada ajuste con su `value` y si está `locked`. Un ajuste que fija el archivo de configuración o el entorno queda bloqueado: cambiarlo responde `409 Conflict` y no cambia nada, para que un despliegue declarativo siga siendo la fuente de verdad. Un reporte toma estos ajustes al registrarse, si ni su registro ni su perfil dan los suyos; los reportes ya registrados conservan los suyos.

Los periodos de [retención](reports.md#retención) cambian de la misma forma, en `retention`, como en `{ "retention": { "negative_days": 30 } }`, y se aplican desde la próxima ejecución, que ocurre cada hora.

## Al detenerse

Al recibir `SIGINT` o `SIGTERM`, modlet deja de aceptar peticiones, termina las que están abiertas y da a las moderaciones en curso `MODLET_JOB_GRACE_PERIOD` para terminar. Las que sigan en marcha se cancelan y se reintentan en el siguiente arranque. Una segunda señal lo detiene al instante.

## En NixOS

El flake expone un módulo de NixOS que ejecuta modlet como servicio de systemd:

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

| Opción                 | Define                   |
| ---------------------- | ------------------------ |
| `port`                 | `MODLET_PORT`                   |
| `promptInjectionGuard` | `MODLET_PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `MODLET_JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `MODLET_SWEEP_INTERVAL`         |
| `settings` | Las demás claves de `modlet.toml` |

`settings` escribe las claves que las demás opciones no cubren en el `modlet.toml` que lee el servicio, como en `settings.database.url = "…"`. Ese archivo va a la Nix store, así que los secretos van en `secretsFile`.

`promptInjectionGuard` es null por defecto, lo que deja la protección a la API; cualquier opción o clave de `settings` que definas bloquea su ajuste.

`secretsFile` es un archivo de entorno que contiene `MODLET_DATABASE_URL` y `MODLET_ENCRYPTION_KEY`. systemd lo carga cuando arranca el servicio, así que nunca pasa por la Nix store, y funciona con gestores de secretos como sops-nix. El módulo también pone `modlet` en el `PATH` del sistema, para [`modlet token create`](authentication.md).
