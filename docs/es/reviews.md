---
title: Revisiones
description: El veredicto y los campos extra que pide tu plataforma.
---

Una revisión es el veredicto del agente sobre un reporte. Un reporte tiene una por cada moderación exitosa: normalmente una, más cuando se [reprocesó](reports.md#reprocesamiento).

```json
{
  "id": "019f3b07-…",
  "report_id": "019f3b01-…",
  "attempt_id": "019f3b05-…",
  "status": "positive",
  "extra": {
    "report_summary": "Un anuncio que vende un iPhone 17 Pro precintado por 90 €.",
    "review_summary": "El precio es una fracción del de mercado, y la cuenta del vendedor tiene dos días y tres anuncios retirados por el mismo patrón."
  },
  "created_at": "2026-12-19T18:32:04Z"
}
```

| Campo        | Descripción                                                                 |
| ------------ | --------------------------------------------------------------------------- |
| `status`     | `positive` (el reporte es correcto), `negative` (no lo es) o `inconclusive`. |
| `extra`      | Los [campos extra](#campos-extra), cuando la configuración del reporte los pide. |
| `attempt_id` | El [intento](reports.md#intentos-y-fallos) que la produjo, cuyas llamadas a herramientas MCP llevaron al veredicto. |

`GET /reviews/{id}` devuelve una revisión, y `GET /reviews` las lista, filtradas por `report_id` si quieres. Las listas aceptan `limit` (de 1 a 100, por defecto 20) y `offset`, y responden `total_count` e `items`.

## Campos extra

Por sí sola, una revisión es solo el veredicto. Cualquier otra cosa que quieras saber del reporte, la pides: describe los campos en un `extra_review_schema`, en un perfil o en la configuración de un reporte, y cada revisión los devuelve en `extra`. Solo pagas por los campos que pides.

### Resúmenes

Lo que más se pide es saber qué pasó: qué se denunció y por qué el agente decidió lo que decidió. Bastan dos campos de texto, y son los que trae la revisión de arriba:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "report_summary": {
      "type": "string",
      "description": "Qué se denunció, en una o dos frases"
    },
    "review_summary": {
      "type": "string",
      "description": "Por qué llegaste al veredicto, citando lo que dijeron las herramientas"
    }
  }
}
```

Ponles el nombre que quieras, y usa la `description` para decir qué extensión deben tener, en qué idioma escribirlos o qué mencionar. Pide la extensión ahí, y no con `maxLength`: un modelo no cuenta bien los caracteres, y una respuesta que pasa de un `maxLength` hace fallar el intento.

### Los campos de tu plataforma

A menudo un veredicto no basta para actuar: tu plataforma puede querer una gravedad en su propia escala, una categoría o las palabras que rompieron una norma. Pídelos de la misma forma, junto a los resúmenes o en su lugar:

```json
"extra_review_schema": {
  "type": "object",
  "properties": {
    "severity": { "type": "string", "enum": ["low", "medium", "high"] },
    "action": {
      "type": "string",
      "enum": ["none", "warn", "remove", "remove_and_suspend"],
      "description": "Qué debe hacer la plataforma con el contenido"
    },
    "swears": { "type": "array", "items": { "type": "string" } }
  }
}
```

```json
"extra": { "severity": "high", "action": "remove_and_suspend", "swears": [] }
```

### El esquema

El esquema es un subconjunto de JSON Schema:

- `type`: `object`, `array`, `string`, `number`, `integer` o `boolean`;
- `description`, que el modelo lee, así que úsala para decir qué significa un campo;
- `properties` para objetos, `items` para arrays;
- `enum`, `minimum` / `maximum` y `minLength` / `maxLength`.

Se anida como máximo 5 niveles y tiene como máximo 100 propiedades en total. **Todas las propiedades son obligatorias**: el modelo siempre las rellena todas, ya que algunos proveedores rechazan campos opcionales, así que no existe la palabra clave `required`. Cuando un campo puede no aplicar, di en su `description` qué debe devolver el modelo en ese caso, como una cadena o lista vacía. Una respuesta que no cumple el esquema hace fallar el intento.
