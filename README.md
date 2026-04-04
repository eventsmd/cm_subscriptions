# cm_subscriptions

Telegram-бот для уведомлений об отключениях коммунальных услуг в ПМР (Приднестровье).

Пользователи подписываются на интересующие адреса и получают уведомления при плановых отключениях воды, электричества и других услуг.

## Архитектура

Сервис состоит из трёх параллельных компонентов:

- **Telegram Bot** — обрабатывает команды пользователей (`/subscribe`, `/list`, `/delete`), подписки на адреса через inline-кнопки
- **SQS Poller** — получает готовые уведомления из AWS SQS (от [events-workflow](https://github.com/eventsmd/events-workflow)) и отправляет их подписчикам в Telegram
- **Metrics Server** — Prometheus-метрики на `:8080/metrics`

## Команды бота

| Команда | Описание |
|---------|----------|
| `/start` | Приветственное сообщение |
| `/subscribe <адр��с>` | Подписаться на город/улицу |
| `/list` | Показать свои подписки |
| `/delete` | Удалить подписку |

При получении уведомления об отключении к сообщению прикрепляется кнопка **"Показа��ь оригинал"** для просмотра исходного сообщения от поставщика услуг.

## Переменные окружения

| Пере��енная | Описание |
|------------|----------|
| `TELEGRAM_BOT_TOKEN` | Токен Telegram бота |
| `SQS_QUEUE_URL` | URL очереди AWS SQS |
| `AWS_REGION` | Регион AWS |
| `AWS_ACCESS_KEY_ID` | AWS Access Key |
| `AWS_SECRET_ACCESS_KEY` | AWS Secret Key |
| `POSTGRES_CONN_STR` | Строка подключения к PostgreSQL |

## Запуск

```bash
export TELEGRAM_BOT_TOKEN=...
export SQS_QUEUE_URL=...
export AWS_REGION=...
export AWS_ACCESS_KEY_ID=...
export AWS_SECRET_ACCESS_KEY=...
export POSTGRES_CONN_STR=...

go run cmd/server/main.go
```

## Стек

Go 1.20, PostgreSQL, AWS SQS, Telegram Bot API v5, Prometheus
