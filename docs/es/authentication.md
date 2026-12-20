---
title: Autenticación
description: Tokens de la API, los grupos de permisos que dicen qué puede hacer cada uno, cómo emitir el primero y cómo revocarlos.
---

Toda petición, salvo `/ping`, `/docs` y la especificación OpenAPI, necesita un token de la API:

```http
Authorization: Bearer modlet_…
```

Un token ausente, desconocido, caducado o revocado recibe el mismo `401`. Un token cuyo grupo no tiene el permiso que exige una operación recibe `403`.

## El primer token

La API no puede emitir un token a quien no tiene ninguno, así que el primero sale del binario `modlet`, contra la misma base de datos que la API:

```sh
MODLET_DATABASE_URL=… modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Pertenece al grupo `administrator`, que puede hacerlo todo; `-group` lo pone en otro. Usa el mismo comando si alguna vez pierdes todos los tokens.

## Más tokens

```sh
curl http://localhost:8080/tokens \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "forum-backend", "group": "moderation", "expires_in_days": 90 }'
```

| Campo             | Descripción                                                                 |
| ----------------- | --------------------------------------------------------------------------- |
| `name`            | Para quién es el token. Único; minúsculas, dígitos, `-` y `_`.              |
| `group`           | El [grupo de permisos](#grupos-de-permisos) del token.                      |
| `expires_in_days` | Días hasta que caduca, de 1 a 3650.                                         |
| `never_expires`   | `true` para un token que no caduca nunca. Indica este o `expires_in_days`, no ambos. |

La respuesta trae el token en `token`. Solo se muestra entonces: modlet guarda un hash SHA-256 de él, nunca el token en sí.

`GET /tokens` y `GET /tokens/{id}` los listan, con su grupo y sin el secreto. Su `last_used_at` dice cuándo llegó por última vez una petición con cada uno, con alrededor de un minuto de retraso, para que encuentres los tokens que ya nadie usa.

## Grupos de permisos

Un grupo dice qué pueden hacer sus tokens, y cada token pertenece exactamente a uno. Varios tokens pueden compartir un grupo: por ejemplo, un token por plataforma moderada por el mismo modlet, todos en `moderation`, cada uno revocable por separado.

Un permiso es un recurso y una acción, `read` o `write`, como `reports:write`. Escribir un recurso incluye leerlo.

| Recurso       | `read`                          | `write`                                       |
| ------------- | ------------------------------- | --------------------------------------------- |
| `reports`     | Reports y sus intentos          | Registrarlos y reprocesarlos                  |
| `reviews`     | Reviews                         | —                                             |
| `providers`   | Proveedores                     | Añadirlos y cambiarlos                        |
| `profiles`    | Perfiles                        | Añadirlos y cambiarlos                        |
| `mcp_servers` | Servidores MCP                  | Añadirlos y cambiarlos                        |
| `webhooks`    | Webhooks                        | Añadirlos y cambiarlos                        |
| `tokens`      | Tokens                          | Emitirlos y revocarlos                        |
| `groups`      | Grupos                          | Añadirlos, cambiarlos y borrarlos             |

modlet trae cuatro grupos, que no se pueden cambiar ni borrar:

| Grupo           | Permisos                                           | Para                                  |
| --------------- | -------------------------------------------------- | ------------------------------------- |
| `administrator` | Todo                                               | Quien opera modlet                    |
| `moderation`    | `reports:write`, `reviews:read`                    | Una plataforma que envía reports      |
| `read`          | Todo `read`                                        | Paneles y auditoría                   |
| `maintenance`   | `reports:write`, `settings:write` y todo `read`    | Quien mantiene los reports en orden   |

Crea los tuyos con `POST /groups`:

```sh
curl http://localhost:8080/groups \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "dashboard", "description": "Vista en vivo de la moderación", "permissions": ["reports:read", "reviews:read", "webhooks:read"] }'
```

`GET /groups` y `GET /groups/{id}` los listan, `PATCH /groups/{id}` cambia la `description` y los `permissions` de todos los tokens del grupo a la vez, y `DELETE /groups/{id}` borra un grupo al que no pertenece ningún token, ni siquiera revocado (si no, `409`).

Un token nunca reparte más de lo que tiene: emitir un token, revocar uno, y crear, cambiar o borrar un grupo exigen que el token de la petición tenga todos los permisos que el grupo concede, o reciben `403`. Así, un token que puede escribir tokens no puede emitirse un `administrator`.

## Revocar

```sh
curl -X POST http://localhost:8080/tokens/{id}/revoke -H "Authorization: Bearer $MODLET_TOKEN"
```

La revocación es definitiva: un token revocado no puede volver a estar activo, ya que los tokens se revocan porque se filtraron. Emite uno nuevo en su lugar.
