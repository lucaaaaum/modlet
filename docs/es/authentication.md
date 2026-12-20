---
title: Autenticación
description: Tokens de la API, cómo emitir el primero y cómo revocarlos.
---

Toda petición, salvo `/ping`, `/docs` y la especificación OpenAPI, necesita un token de la API:

```http
Authorization: Bearer modlet_…
```

Un token ausente, desconocido, caducado o revocado recibe el mismo `401`.

## El primer token

La API no puede emitir un token a quien no tiene ninguno, así que el primero sale del binario `modlet`, contra la misma base de datos que la API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Usa el mismo comando si alguna vez pierdes todos los tokens.

## Más tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "expires_in_days": 90 }'
```

| Campo             | Descripción                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Para quién es el token. Único; minúsculas, dígitos, `-` y `_`.              |
| `expires_in_days` | Días hasta que caduca, de 1 a 3650.                                         |
| `never_expires`   | `true` para un token que no caduca nunca. Indica este o `expires_in_days`, no ambos. |

La respuesta trae el token en `token`. Solo se muestra entonces: modlet guarda un hash SHA-256 de él, nunca el token en sí.

`GET /tokens` y `GET /tokens/{id}` los listan, sin el secreto.

## Revocar

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

La revocación es definitiva: un token revocado no puede volver a estar activo, ya que los tokens se revocan porque se filtraron. Emite uno nuevo en su lugar.
