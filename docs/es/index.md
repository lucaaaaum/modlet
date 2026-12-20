---
title: Introducción
description: Qué es modlet y cómo un reporte se convierte en un veredicto.
---

Del sufijo *-let* del inglés medio, un *modlet* es un pequeño moderador. Es una API HTTP que modera contenido con un agente LLM, así que cualquier plataforma capaz de hacer una llamada HTTPS puede usarla.

## Cómo funciona

1. Tu plataforma registra un **reporte** con `POST /reports`: el contenido denunciado, en el formato JSON en que la plataforma ya lo guarda, y la configuración que lo modera.
2. modlet responde `201 Created` al instante, con el reporte `pending`, y pone su moderación en cola.
3. Un agente LLM lee el reporte. Si registraste **servidores MCP**, puede llamar a sus herramientas para buscar contexto, como el historial del usuario o el anuncio denunciado.
4. modlet guarda el veredicto del agente como una **revisión** y avisa a tu plataforma con un **webhook** firmado, o la plataforma lo lee con `GET /reports/{id}` y `GET /reviews`.

Una revisión dice si el reporte tiene razón:

| Veredicto      | Significado                                                          |
| -------------- | -------------------------------------------------------------------- |
| `positive`     | El reporte es correcto: el contenido incumple las normas.            |
| `negative`     | El reporte no es correcto: el contenido está bien.                   |
| `inconclusive` | El agente no pudo decidir, ni siquiera consultando sus herramientas. |

Lo que tu plataforma haga con el veredicto (quitar una publicación, suspender una cuenta, pasarlo a una persona) es cosa suya. modlet solo modera.

## Las piezas

| Recurso         | Qué contiene                                              | Página                                  |
| --------------- | --------------------------------------------------------- | --------------------------------------- |
| `/ai/providers` | Cuentas en APIs de LLM y sus claves                       | [Proveedores](providers.md)             |
| `/ai/profiles`  | Configuraciones de moderación con nombre                  | [Perfiles](profiles.md)                 |
| `/ai/mcp`       | Servidores MCP que el agente puede consultar              | [Servidores MCP](mcp-servers.md)        |
| `/reports`      | Reportes por moderar, y los intentos de moderarlos        | [Reportes](reports.md)                  |
| `/reviews`      | Los veredictos                                            | [Revisiones](reviews.md)                |
| `/webhooks`     | Endpoints avisados cuando un reporte se revisa o falla    | [Webhooks](webhooks.md)                 |
| `/tokens`       | Tokens de la API                                          | [Autenticación](authentication.md)      |
| `/groups`       | Grupos de permisos de los tokens | [Autenticación](authentication.md#grupos-de-permisos) |

Empieza por [Primeros pasos](getting-started.md), que pone modlet en marcha y modera un primer reporte. Mientras la API corre, su referencia completa está en `/docs`, y la especificación OpenAPI en `/openapi.json` (o `/openapi.yaml`).

¿Te atascaste o encontraste un error? Consulta [Soporte y errores](support.md).
