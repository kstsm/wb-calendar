# WB-Calendar

HTTP-сервер для работы с небольшим календарем событий.

## Возможности

- CRUD для событий (создать, обновить, удалить)
- Получение событий на день, неделю и месяц
- JSON-запросы и URL-формы поддерживаются
- Middleware логирования запросов
- Хранение событий в памяти (map)
- Разделение бизнес-логики и HTTP-слоя
- Unit-тесты для основных функций

## Установка и сборка
````bash
# Клонирование репозитория
git clone github.com/kstsm/wb-calendar

### Настройка переменных окружения
Создайте `.env` файл, скопировав в него значения из `.env.example`, и укажите необходимые параметры.
````
## Пример использования

### POST `http://localhost:8080/create_event` — создание нового события
````bash
{
  "user_id": 1,
  "date": "2025-09-09",
  "event": "Экзамен
}
````

### POST `http://localhost:8080/update_event` — обновление существующего события
````bash
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user_id": 1,
  "date": "2025-09-20",
  "event": "Пересдача"
}
````

### POST `http://localhost:8080/delete_event`  — удаление события
````bash
{
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
````

### GET `http://localhost:8080/events_for_day`  — получить все события на день
````bash
GET http://localhost:8080/events_for_day?user_id=1&date=2025-09-09
````

### GET `http://localhost:8080/events_for_week`  — получить все события на неделю
````bash
GET `http://localhost:8080/events_for_week?user_id=1&date=2025-09-09
````

### GET `http://localhost:8080/events_for_month` — получить все события на месяц
````bash
GET http://localhost:8080/events_for_month?user_id=1&date=2025-09
````

## golint и go vet

Для запуска проверок:

```bash
# Установка golangci-lint 
go install golang.org/x/lint/golint@latest

# Проверка golint
golint ./...

# Проверка go vet
go vet ./...
```

В код добавлены комментарии, чтобы удовлетворить требования golint. `go vet` и `golint` проходит без предупреждений.

## Запуск юнит‑тестов

Проект содержит юнит‑тесты для всей бизнес логики.

```bash
go test ./internal...
```