# Pizzaro Notification Service

Внутренний сервис доставки уведомлений. Не хранит коды входа и не требует базы данных.

- cmd/api — HTTP-сервер на порту 8080.
- internal/server — доступ к /api/ по Bearer-токену SERVICE_TOKEN.
- GET /health и /ready показывают состояние процесса без проверки внешнего почтового сервера.

Запуск после настройки окружения — `go run ./cmd/api`. Сборка — `docker build -t pizzaro/notification-service:local .`.
Задайте SERVICE_TOKEN, EMAIL_HOST, EMAIL_PORT, EMAIL_USER (адрес отправителя) и EMAIL_PASS. Порт 465 использует TLS сразу, остальные требуют STARTTLS и SMTP AUTH PLAIN.

## Доставка кода входа

internal/notifications проверяет запрос, internal/mailer формирует письмо и передаёт его SMTP-серверу. POST /api/notifications/otp принимает JSON с полями email и code (строка из шести цифр). 204 означает приём сервером SMTP, 400 — ошибка данных, 401 — отказ в доступе, 502 — ошибка передачи. Автоматических повторов нет.

Настройте на сервере Next.js NOTIFICATION_SERVICE_URL и NOTIFICATION_SERVICE_TOKEN (значение SERVICE_TOKEN). Используйте защищённый канал, исключите тела запросов из журналов. Без URL работает прежняя отправка через Nodemailer.
