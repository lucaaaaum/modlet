---
title: Primeros pasos
description: Pon en marcha modlet, emite un token y modera un primer reporte.
---

Esta página pone en marcha modlet en tu máquina y modera un reporte de principio a fin.

## 1. Consigue el binario

Descarga el binario para tu sistema desde la [última versión](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` o `aarch64-linux`), o compílalo desde el código:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

En NixOS, usa el módulo; consulta [Configuración](configuration.md#en-nixos).

## 2. Inícialo

modlet necesita una base de datos PostgreSQL. Crea y migra su esquema por sí mismo al arrancar.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` cifra las claves de API de los proveedores en la base de datos. Genérala una vez, con `openssl rand -base64 32`, y consérvala: las claves cifradas con ella no se pueden leer con otra.

La API escucha en el puerto `8080`. `GET /ping` no necesita token y te dice si está en marcha. [Configuración](configuration.md) enumera los demás ajustes.

## 3. Emite un token

Todas las demás peticiones necesitan un token de la API. La API no puede emitir el primero sin un token, así que el propio binario lo emite directamente en la base de datos:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Muestra el token una sola vez. Guárdalo: modlet solo conserva su hash. Pertenece al grupo `administrator`, que puede hacerlo todo; da a tus plataformas tokens de [grupos](authentication.md#grupos-de-permisos) más restringidos.

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. Registra un proveedor

Un proveedor es una cuenta en una API de LLM. Su `name` es el prefijo de los modelos que elijas después.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

Consulta [Proveedores](providers.md) para los demás tipos, incluidos Ollama y cualquier servidor compatible con OpenAI.

## 5. Registra un reporte

Un reporte lleva el contenido denunciado en `payload`, con cualquier forma, y la configuración que lo modera. Aquí la configuración va en línea, y pide al agente que explique su veredicto en una `explanation`; para algo que registres más de una vez, crea un [perfil](profiles.md) y envía su Id.

```sh
curl http://localhost:8080/reports \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "configuration": {
      "model": "openai/gpt-5",
      "extra_review_schema": {
        "type": "object",
        "properties": {
          "explanation": { "type": "string", "description": "Por qué llegaste al veredicto, en una o dos frases" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "Aquí nadie te quiere. Desconéctate y no vuelvas nunca."
    }
  }'
```

La respuesta es el reporte, `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. Lee el veredicto

Cuando el agente termina, el reporte queda `reviewed`, y su revisión contiene el veredicto:

```sh
curl "http://localhost:8080/reviews?report_id=019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04" \
  -H "Authorization: Bearer $MODLET_TOKEN"
```

```json
{
  "total_count": 1,
  "items": [
    {
      "status": "positive",
      "extra": {
        "explanation": "El comentario ataca a un usuario con hostilidad y nada más, lo que es acoso."
      },
      …
    }
  ]
}
```

El veredicto siempre está; la `explanation` está porque el reporte la pidió. Cualquier campo que necesite tu plataforma se pide de la misma forma; consulta [Revisiones](reviews.md#campos-extra).

Consultar periódicamente funciona, pero una plataforma suele preferir que le avisen: registra un [webhook](webhooks.md) y añádelo a los `webhooks` del reporte.
