# Subscription Aggregator Service

Микросервис на Go для агрегации и управления подписками пользователей. Позволяет отслеживать расходы, добавлять новые подписки и рассчитывать общую стоимость за определенный период.

---

## Архитектура проекта
Проект структурирован по принципам Clean Architecture:
* `cmd/app/main.go` — точка входа в приложение.
* `config/` — конфигурационные файлы проекта.
* `internal/domain/` — бизнес-логика, модели данных и кастомные типы.
* `internal/handler/` — HTTP-слой, обработка запросов и валидация.
* `internal/usecase/` — слой бизнес-логики (usecases).
* `internal/repository/` — слой взаимодействия с базой данных (PostgreSQL).
* `migrations/` — SQL-миграции для инициализации схемы базы данных.

---

## Как запустить проект

### 1. Клонирование репозитория

git clone [https://github.com/Leropa/subscription-aggregator.git](https://github.com/Leropa/subscription-aggregator.git)
cd subscription-aggregator

2. Запуск через Docker Compose
Сервис полностью контейнеризирован. Запуск приложения, базы данных PostgreSQL и автоматическое применение миграций выполняется одной командой:

Bash
docker compose up --build
После успешного запуска сервис будет доступен по адресу: http://localhost:8080.

API Endpoints & Примеры запросов
1. Создание подписки (POST /subscriptions)
Важно: Поле start_date использует кастомный формат MM-YYYY.

Request Body (JSON):

JSON
{
    "user_id": "123e4567-e89b-12d3-a456-426614174000",
    "service_name": "Spotify Premium",
    "price": 199,
    "start_date": "06-2026"
}
Response (201 Created):

JSON
{
    "id": "f3904ae9-6a58-474e-8e78-6cd19e0b8372",
    "service_name": "Spotify Premium",
    "price": 199,
    "user_id": "123e4567-e89b-12d3-a456-426614174000",
    "start_date": "06-2026"
}

2. Получение подписки по ID (GET /subscriptions/{id})
URL: http://localhost:8080/subscriptions/f3904ae9-6a58-474e-8e78-6cd19e0b8372

3. Обновление подписки (PUT /subscriptions/{id})
Request Body (JSON):

JSON
{
    "service_name": "Spotify Family",
    "price": 299,
    "user_id": "123e4567-e89b-12d3-a456-426614174000",
    "start_date": "06-2026"
}
4. Удаление подписки (DELETE /subscriptions/{id})
5. Получение списка всех подписок (GET /subscriptions)
6. Подсчет общей стоимости подписок (GET /subscriptions/total)
Возвращает суммарную стоимость подписок за указанный период.

Query параметры:

start (обязательный, формат MM-YYYY)

end (обязательный, формат MM-YYYY)

user_id (опциональный)

service_name (опциональный)

Пример запроса: GET /subscriptions/total?start=01-2026&end=12-2026&user_id=123e4567-e89b-12d3-a456-426614174000

JSON
{
    "total_cost": 199
}
