---
title: Configuración
description: Las variables de entorno que lee modlet, y el módulo de NixOS.
---

modlet lee sus ajustes de variables de entorno. Un valor que no puede usar le impide arrancar, indicando el motivo, en lugar de funcionar con un valor por defecto que no elegiste.

| Variable                 | Por defecto                                                          | Descripción                                                                                                                      |
| ------------------------ | -------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `DATABASE_URL`           | `postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable`   | Cadena de conexión de PostgreSQL. modlet migra el esquema al arrancar.                                                           |
| `ENCRYPTION_KEY` | | Obligatoria. 32 bytes aleatorios en base64, como la salida de `openssl rand -base64 32`, que cifran las claves de API de los proveedores en la base de datos. Consérvala: si cambia, vuelve a definir la `api_key` de cada proveedor. |
| `PORT`                   | `8080`                                                               | Puerto en el que escucha la API, de 1 a 65535.                                                                                   |
| `PROMPT_INJECTION_GUARD` | `true`                                                               | Si los reportes reciben la [protección contra prompt injection](reports.md#la-protección-contra-prompt-injection) cuando ni su registro ni su perfil lo eligen. |
| `JOB_GRACE_PERIOD`       | `60s`                                                                | Cuánto tiempo tienen las moderaciones en curso para terminar cuando modlet se detiene, como duración de Go, por ejemplo `60s` o `2m`. |
| `SWEEP_INTERVAL`         | `1m`                                                                 | Cada cuánto busca modlet los reportes cuya moderación se abandonó y los marca como `failed`, como duración de Go, por ejemplo `1m`. |

## Al detenerse

Al recibir `SIGINT` o `SIGTERM`, modlet deja de aceptar peticiones, termina las que están abiertas y da a las moderaciones en curso `JOB_GRACE_PERIOD` para terminar. Las que sigan en marcha se cancelan y se reintentan en el siguiente arranque. Una segunda señal lo detiene al instante.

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
| `port`                 | `PORT`                   |
| `promptInjectionGuard` | `PROMPT_INJECTION_GUARD` |
| `jobGracePeriod`       | `JOB_GRACE_PERIOD`       |
| `sweepInterval`        | `SWEEP_INTERVAL`         |

`secretsFile` es un archivo de entorno que contiene `DATABASE_URL` y `ENCRYPTION_KEY`. systemd lo carga cuando arranca el servicio, así que nunca pasa por la Nix store, y funciona con gestores de secretos como sops-nix. El módulo también pone `modlet` en el `PATH` del sistema, para [`modlet token create`](authentication.md).
