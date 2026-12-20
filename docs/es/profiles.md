---
title: Perfiles
description: Configuraciones de moderación con nombre, usadas al registrar reportes.
---

Un perfil es una configuración de moderación con nombre: el modelo, cómo razona, qué se le dice, qué herramientas puede usar y quién se entera del veredicto. Registra reportes con su Id en lugar de repetir la configuración en cada uno.

```sh
curl http://localhost:8080/ai/profiles \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "marketplace-listings",
    "model": "openai/gpt-5",
    "effort": "medium",
    "system_prompt": "Moderas anuncios de un marketplace de segunda mano. …",
    "mcp_servers": ["forum"],
    "webhooks": ["019f3a2d-…"]
  }'
```

| Campo                    | Descripción                                                                                         |
| ------------------------ | --------------------------------------------------------------------------------------------------- |
| `name`                   | Único; minúsculas, dígitos, `-` y `_`.                                                              |
| `model`                  | `provider/model`; consulta [Proveedores](providers.md).                                             |
| `effort`                 | `none` … `max`; omítelo para el valor por defecto del proveedor.                                    |
| `system_prompt`          | Lo que se le dice al modelo antes del reporte. Omítelo para usar el [system prompt por defecto](configuration.md#cambiar-ajustes-por-la-api) del servidor. |
| `prompt_injection_guard` | `true` o `false`; omítelo para seguir los [ajustes](configuration.md#cambiar-ajustes-por-la-api) del servidor. Consulta [Reportes](reports.md#la-protección-contra-prompt-injection). |
| `max_steps`              | Máximo de llamadas al modelo que hace el agente en una moderación, de 1 a 50. Por defecto, 10.      |
| `mcp_servers`            | [Servidores MCP](mcp-servers.md) que el agente puede consultar, cada uno por su Id o su nombre.     |
| `webhooks` | Ids de los [webhooks](webhooks.md) avisados de los eventos de los reportes, además de los globales, que no se pueden incluir. |
| `extra_review_schema`    | Campos extra que lleva cada revisión; consulta [Revisiones](reviews.md#campos-extra).               |
| `description`            | Texto libre.                                                                                        |

## Los perfiles no cambian

Todo salvo `description` y `status` queda fijo una vez creado el perfil, así que un perfil siempre describe los reportes moderados con él. Para cambiar la configuración, crea un perfil nuevo y pon el `status` del antiguo en `inactive` con `PATCH /ai/profiles/{id}`: los perfiles inactivos no se pueden usar en reportes nuevos.

Un reporte puede, aun así, cambiar cualquier campo de su perfil solo para sí; consulta [Reportes](reports.md#la-configuración-de-moderación).
