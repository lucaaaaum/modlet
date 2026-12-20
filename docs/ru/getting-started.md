---
title: Быстрый старт
description: Запустите modlet, выпустите токен и отмодерируйте первую жалобу.
---

На этой странице мы запустим modlet на вашей машине и отмодерируем одну жалобу от начала до конца.

## 1. Получите бинарный файл

Скачайте бинарный файл для своей системы из [последнего релиза](https://github.com/lucaaaaum/modlet/releases/latest) (`x86_64-linux` или `aarch64-linux`) или соберите его из исходников:

```sh
nix build github:lucaaaaum/modlet#modlet   # or, from a clone, go build ./cmd/modlet with Go 1.27
```

В NixOS используйте модуль; см. [Настройка](configuration.md#в-nixos).

## 2. Запустите

modlet нужна база данных PostgreSQL. Схему он создаёт и мигрирует сам при запуске.

```sh
export MODLET_DATABASE_URL='postgresql://modlet:secret@localhost:5432/modlet?sslmode=disable'
export MODLET_ENCRYPTION_KEY='…'   # generated once: openssl rand -base64 32
modlet
```

`MODLET_ENCRYPTION_KEY` шифрует ключи API провайдеров в базе данных. Создайте её один раз командой `openssl rand -base64 32` и сохраните: ключи, зашифрованные ею, нельзя прочитать другой.

API слушает порт `8080`. `GET /ping` не требует токена и показывает, что сервис работает. Остальные параметры перечислены в разделе [Настройка](configuration.md).

## 3. Выпустите токен

Всем остальным запросам нужен токен API. Без токена API не может выпустить первый, поэтому его выпускает сам бинарный файл, напрямую в базу:

```sh
modlet token create -name admin -never-expires   # or -expires-in-days 90
```

Токен выводится один раз. Сохраните его: modlet хранит только его хеш. Он входит в группу `administrator`, которой разрешено всё; выдавайте своим платформам токены более узких [групп](authentication.md#группы-прав).

```sh
export MODLET_TOKEN='modlet_…'
```

## 4. Зарегистрируйте провайдера

Провайдер — это аккаунт в API языковой модели. Его `name` станет префиксом моделей, которые вы выберете потом.

```sh
curl http://localhost:8080/ai/providers \
  -H "Authorization: Bearer $MODLET_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "name": "openai", "kind": "openai", "api_key": "sk-…" }'
```

Другие типы, включая Ollama и любой сервер, совместимый с OpenAI, описаны на странице [Провайдеры](providers.md).

## 5. Зарегистрируйте жалобу

Жалоба несёт контент в `payload`, в любом виде, и настройки, с которыми его модерировать. Здесь настройки переданы прямо в запросе и просят агента объяснить решение в поле `explanation`; для того, что вы регистрируете больше одного раза, создайте [профиль](profiles.md) и передавайте его Id.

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
          "explanation": { "type": "string", "description": "Почему вы пришли к этому решению, в одном-двух предложениях" }
        }
      }
    },
    "payload": {
      "type": "comment",
      "reason": "harassment",
      "text": "Тебе здесь никто не рад. Выходи и больше не возвращайся."
    }
  }'
```

В ответ приходит жалоба в статусе `pending`:

```json
{ "id": "019f3b01-f4e2-7c1a-9d4b-2a8e5c7b1e04", "status": "pending", … }
```

## 6. Прочитайте вердикт

Когда агент закончит, жалоба перейдёт в статус `reviewed`, а её вердикт будет содержать решение:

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
        "explanation": "Комментарий направлен против пользователя и не содержит ничего, кроме враждебности, — это травля."
      },
      …
    }
  ]
}
```

Решение есть всегда; `explanation` есть потому, что его запросила жалоба. Любое поле, нужное вашей платформе, запрашивается так же; см. [Вердикты](reviews.md#дополнительные-поля).

Периодический опрос работает, но платформе обычно удобнее получать уведомления: зарегистрируйте [вебхук](webhooks.md) и добавьте его в `webhooks` жалобы.
