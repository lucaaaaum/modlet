---
title: Proveedores
description: Cuentas en APIs de LLM, y cómo los modelos llevan su nombre.
---

Un proveedor es una cuenta en una API de LLM. Los modelos siempre llevan el nombre del proveedor en que corren, como `provider/model`: con un proveedor llamado `openai`, `openai/gpt-5`.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

| Campo         | Descripción                                                                                           |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| `name`        | Único, y no puede cambiar después. Minúsculas, dígitos, `-` y `_`: sin barra, porque es el prefijo de los nombres de modelo. |
| `kind`        | La API que habla; ver abajo. No puede cambiar después.                                                |
| `base_url`    | El endpoint, cuando no es el predeterminado.                                                          |
| `api_key`     | La clave de la cuenta. Solo escritura: modlet nunca la devuelve, solo `has_api_key`. Se guarda cifrada con `MODLET_ENCRYPTION_KEY`. |
| `description` | Texto libre.                                                                                          |

## Tipos

| Tipo            | `api_key`    | `base_url`                                                    |
| --------------- | ------------ | ------------------------------------------------------------- |
| `openai`        | Obligatoria  | Opcional                                                      |
| `anthropic`     | Obligatoria  | Opcional                                                      |
| `google`        | Obligatoria  | Opcional                                                      |
| `openrouter`    | Obligatoria  | Opcional                                                      |
| `ollama`        | Opcional     | La raíz del servidor; por defecto `http://localhost:11434`    |
| `openai_compat` | Opcional     | Obligatoria: cualquier servidor que hable la API de OpenAI    |

El modelo es el identificador del propio proveedor, tras la primera barra, así que puede contener barras: `openrouter/anthropic/claude-sonnet-5-5`.

## Esfuerzo

Los perfiles y los reportes pueden pedir un nivel de razonamiento (`effort`): `none`, `minimal`, `low`, `medium`, `high`, `xhigh` o `max`. Un proveedor que no tiene un nivel recibe el más cercano que tenga; por ejemplo, Anthropic no tiene `none` ni `minimal`, así que ambos pasan a `low`. Omítelo para usar el valor por defecto del proveedor.

## Cambiar un proveedor

`PATCH /ai/providers/{id}` cambia `description`, `base_url` (una cadena vacía restaura el predeterminado), `api_key` y `status`. Un proveedor nunca se borra, ya que los reportes moderados con él siguen apuntándole: cambia su `status` a `inactive`, y las moderaciones que lo necesiten fallarán al instante en lugar de reintentarse.
