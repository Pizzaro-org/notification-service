# Pizzaro Notification Service

Внутренний сервис доставки уведомлений. Не хранит коды входа и не требует базы данных.

- cmd/api — HTTP-сервер на порту 8080.
- internal/server — доступ к /api/ по Bearer-токену SERVICE_TOKEN.
- GET /health и /ready показывают состояние процесса без проверки внешнего почтового сервера.

Запуск после настройки окружения — `go run ./cmd/api`. Сборка — `docker build -t pizzaro/notification-service:local .`.
Задайте SERVICE_TOKEN, EMAIL_HOST, EMAIL_PORT, EMAIL_USER (адрес отправителя) и EMAIL_PASS. Порт 465 использует TLS сразу, остальные требуют STARTTLS и SMTP AUTH PLAIN.
