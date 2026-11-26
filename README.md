# Todo API

Простой REST API для управления пользователями и задачами, написанный на Go (Go + chi).
Проект содержит автоматически генерируемую документацию через Swagger (swaggo).

## Возможности

- CRUD-операции для пользователей (`/api/v1/users`)
- CRUD-операции для задач (`/api/v1/todos`)
- Автоматическая документация Swagger UI
- Валидация входных данных (go-playground/validator)

## Установка и запуск

### Требования

- Go 1.20 или выше
- Установленный swag CLI:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### Запуск

```bash
# Клонировать репозиторий
git clone <https://github.com/KAVRUS-engineer/ai-assist-it>
cd ai-assist-it

# Установить зависимости
go mod tidy

# Сгенерировать документацию (при изменении аннотаций)
swag init -g main.go -o docs

# Запустить сервер
go run main.go
```

Сервер доступен по адресу: http://localhost:8080

## Зависимости

- [go-chi/chi](https://github.com/go-chi/chi) — роутер
- [swaggo/http-swagger](https://github.com/swaggo/http-swagger) — Swagger UI
- [swaggo/swag](https://github.com/swaggo/swag) — генератор документации
- [go-playground/validator](https://github.com/go-playground/validator) — валидация данных

## Документация API

После запуска сервера откройте Swagger UI:

<http://localhost:8080/swagger/index.html>

## Описание моделей

### User (пользователь)

| Поле | Тип | Описание |
| --- | --- | --- |
| `id` | int | Уникальный идентификатор |
| `email` | string | Email пользователя |
| `name` | string | Имя пользователя |
| `created_at` | time | Дата и время создания записи |

### Todo (задача)

| Поле | Тип | Описание |
| --- | --- | --- |
| `id` | int | Уникальный идентификатор задачи |
| `user_id` | int | Идентификатор пользователя-владельца |
| `title` | string | Заголовок задачи (до 200 символов) |
| `description` | string | Описание задачи (до 1000 символов) |
| `done` | bool | Статус выполнения: `true` — выполнена |
| `created_at` | time | Дата и время создания |
| `updated_at` | time | Дата и время последнего обновления |

## Примеры запросов и ответов

### Получить список задач

```bash
curl http://localhost:8080/api/v1/todos
```

Ответ (200 OK):

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "title": "Купить хлеб",
      "description": "Батон нарезной",
      "done": false,
      "created_at": "2026-11-26T20:00:00Z",
      "updated_at": "2026-11-26T20:00:00Z"
    }
  ]
}
```

### Создать задачу

```bash
curl -X POST http://localhost:8080/api/v1/todos -H "Content-Type: application/json" -d "{\"user_id\": 1, \"title\": \"Купить хлеб\", \"description\": \"\", \"done\": false}"
```

Ответ (201 Created): созданная задача с присвоенным `id`.

### Получить задачу по ID

```bash
curl http://localhost:8080/api/v1/todos/1
```

Ответ (200 OK): объект задачи. Если задачи с таким ID нет — 404.

### Обновить задачу

```bash
curl -X PUT http://localhost:8080/api/v1/todos/1 -H "Content-Type: application/json" -d "{\"title\": \"Купить молоко\", \"done\": true}"
```

Передавать можно только те поля, которые нужно изменить (остальные останутся без изменений).

### Удалить задачу

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/1
```

Ответ: 204 No Content (задача удалена).

### Пример ответа с ошибкой

```json
{
  "error": "validation error",
  "message": "Title is required"
}
```

## Структура проекта

```
ai-assist-it/
├── main.go               # Точка входа: роутинг, Swagger UI, запуск сервера
├── internal/
│   ├── handlers/         # HTTP-хендлеры (user.go, todo.go)
│   ├── models/           # Модели данных (User, Todo, DTO запросов)
│   └── ...               # Репозитории, валидация и т.д.
└── docs/                 # Сгенерированная Swagger-документация
    ├── docs.go
    ├── swagger.json
    └── swagger.yaml
```

## Проверка работы

1. Запустите сервер: `go run main.go`
2. Откройте Swagger UI и проверьте все эндпоинты через кнопку **Try it out**
3. Протестируйте запросы через `curl` (примеры выше)

## Лицензия

Проект распространяется под лицензией [MIT](LICENSE).

## Контакты

Автор: KAVRUS-engineer — 4080484@mail.ru
