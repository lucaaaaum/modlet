---
title: Soporte y errores
description: Dónde pedir ayuda, informar de un error o sugerir una funcionalidad.
---

Todo pasa por las [issues de modlet en GitHub](https://github.com/lucaaaaum/modlet/issues): dudas, errores e ideas por igual. Puede que alguien ya se haya topado con lo mismo, así que busca primero en las [issues abiertas y cerradas](https://github.com/lucaaaaum/modlet/issues?q=is%3Aissue); si nada coincide, [abre una nueva](https://github.com/lucaaaaum/modlet/issues/new).

## Pedir ayuda

Si algo en estas páginas no está claro, o modlet no hace lo que esperabas, abre una issue y cuenta qué intentas hacer, qué hiciste y qué pasó. Una duda que la documentación debería haber resuelto es un error de la documentación, y también se corrige.

## Informar de un error

Un error que se puede reproducir se corrige. Incluye:

- **La versión**: la salida de `modlet version`, o la versión que descargaste.
- **Cómo se ejecuta**: el binario, el módulo de NixOS o una compilación desde el código, y la versión de PostgreSQL.
- **Qué hiciste**: la petición, con su cuerpo, o los pasos que llevan al problema.
- **Qué pasó**, y qué esperabas en su lugar.
- **Qué dijo modlet**: la respuesta, las líneas de su log alrededor del problema y, para una moderación que salió mal, los intentos del reporte (`GET /reports/{id}/attempts/{attemptId}`), cuyos `error` y `mcp_tool_calls` suelen decir por qué.

**Nunca publiques secretos.** Quita las claves de API, los tokens (`modlet_…`), los secretos de webhook (`whsec_…`) y las contraseñas de la base de datos de todo lo que pegues, y sustituye los datos personales de los payloads por valores inventados.

## Sugerir una funcionalidad

Abre una issue describiendo el problema que quieres resolver, no solo la solución: qué necesita tu plataforma y por qué lo que hace modlet hoy no basta. El [roadmap](https://github.com/lucaaaaum/modlet/blob/main/ROADMAP.md) recoge lo que ya está planeado.

## Vulnerabilidades de seguridad

No describas una vulnerabilidad en una issue pública, donde cualquiera puede leerla antes de que se corrija. En su lugar, [infórmala en privado](https://github.com/lucaaaaum/modlet/security/advisories/new) desde el botón **Report a vulnerability** de la [pestaña Security](https://github.com/lucaaaaum/modlet/security) del repositorio: solo la ven los mantenedores, y allí puedes seguir la corrección.
