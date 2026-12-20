---
title: Servidores MCP
description: Dale al agente herramientas para buscar contexto sobre lo denunciado.
---

Un reporte rara vez lo dice todo. ¿Es la primera infracción del usuario? ¿El vendedor entregó los últimos diez pedidos? Un servidor MCP deja que el agente le pregunte a tu plataforma: modlet se conecta a él mientras modera y ofrece sus herramientas al agente, que las llama cuando necesita más contexto.

modlet habla el [Model Context Protocol](https://modelcontextprotocol.io) sobre Streamable HTTP. Registra un servidor con su endpoint:

```sh
curl http://localhost:8080/ai/mcp \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "forum",
    "description": "Usuarios, publicaciones e historial de moderación del foro",
    "url": "https://forum.example.com/mcp"
  }'
```

Después, añádelo a los `mcp_servers` de un perfil o de un reporte, por su Id o por su nombre. El nombre de un servidor no cambia una vez registrado, así que los clientes pueden contar con él, y no puede ser un UUID, que se leería como un Id. `GET /ai/mcp` lista los servidores.

## Escribir las herramientas

El agente elige las herramientas por su nombre y su descripción, así que describe qué devuelve cada una y cuándo ayuda: "Devuelve las últimas 50 publicaciones de un usuario, de la más reciente a la más antigua" es mejor que "publicaciones". Las herramientas de solo lectura son la opción segura. modlet modera; actuar sobre el veredicto es trabajo de tu plataforma.

## Lo que hizo el agente

Cada llamada queda registrada con el intento que la hizo: la herramienta, los argumentos, si salió bien y qué respondió (recortado a 10000 bytes). `GET /reports/{id}/attempts/{attemptId}` las devuelve en `mcp_tool_calls`, en el orden en que empezaron, para que veas en qué se basó un veredicto.

Una herramienta que responde con un error hace fallar solo esa llamada: el agente ve el error y sigue. Un servidor al que no se puede llegar cuando empieza la moderación hace fallar el intento, que se reintenta más tarde; consulta [Reportes](reports.md#intentos-y-fallos).
