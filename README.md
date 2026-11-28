# Todo API

Простой REST API для управления пользователями и задачами, написанный на Go (Go + chi).
Проект содержит автоматически генерируемую документацию через Swagger (swaggo).

## Возможности

- CRUD-операции для пользователей (`/api/v1/users`)
- CRUD-операции для задач (`/api/v1/todos`)
- Автоматическая документация Swagger UI
- Валидация входных данных (go-playground/validator)
- Хранение данных **в памяти приложения (in-memory)** — после перезапуска сервера все созданные пользователи и задачи теряются

## Установка и запуск

### Требования

- Go 1.22 или выше (см. `go.mod`)
- Установленный swag CLI:

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### Запуск

```bash
# Клонировать репозиторий
git clone https://github.com/KAVRUS-engineer/ai-assist-it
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
| `email` | string | Email пользователя (уникальный) |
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

### Формат ответов

Все успешные ответы оборачиваются в структуру `SuccessResponse`:

```json
{
  "success": true,
  "data": { }
}
```

Поле `data` содержит либо объект модели, либо массив объектов. При пустом списке возвращается пустой массив `[]`.

## Примеры запросов и ответов

### Пользователи

#### Создать пользователя

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email": "ivan@example.com", "name": "Иван"}'
```

Ответ (201 Created):

```json
{
  "success": true,
  "data": {
    "id": 1,
    "email": "ivan@example.com",
    "name": "Иван",
    "created_at": "2026-11-28T14:00:00Z"
  }
}
```

#### Получить список пользователей

```bash
curl http://localhost:8080/api/v1/users
```

Ответ (200 OK):

```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "email": "ivan@example.com",
      "name": "Иван",
      "created_at": "2026-11-28T14:00:00Z"
    }
  ]
}
```

#### Получить пользователя по ID

```bash
curl http://localhost:8080/api/v1/users/1
```

Ответ (200 OK): обёртка `SuccessResponse` с пользователем в `data`. Если пользователя нет — 404.

#### Обновить пользователя

```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Иван Петров"}'
```

Передавать можно только те поля, которые нужно изменить. Ответ (200 OK): обёртка `SuccessResponse` с обновлённым пользователем.

#### Удалить пользователя

```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

Ответ: 204 No Content (пользователь удалён).

### Задачи

#### Получить список задач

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
      "created_at": "2026-11-28T14:05:00Z",
      "updated_at": "2026-11-28T14:05:00Z"
    }
  ]
}
```

#### Создать задачу

```bash
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "title": "Купить хлеб", "description": "Батон нарезной", "done": false}'
```

Ответ (201 Created): обёртка `SuccessResponse` с созданной задачей (включает присвоенные сервером `id`, `created_at`, `updated_at`).

#### Получить задачу по ID

```bash
curl http://localhost:8080/api/v1/todos/1
```

Ответ (200 OK): обёртка `SuccessResponse` с задачей. Если задачи нет — 404.

#### Обновить задачу

```bash
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Купить молоко", "done": true}'
```

Передавать можно только те поля, которые нужно изменить (остальные останутся без изменений). Ответ (200 OK): обёртка `SuccessResponse` с обновлённой задачей.

#### Удалить задачу

```bash
curl -X DELETE http://localhost:8080/api/v1/todos/1
```

Ответ: 204 No Content (задача удалена).

## Сквозной сценарий

Полная последовательность взаимодействия с API:

```bash
# 1. Создать пользователя
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email": "ivan@example.com", "name": "Иван"}'

# 2. Создать задачу для пользователя
curl -X POST http://localhost:8080/api/v1/todos \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "title": "Купить хлеб", "done": false}'

# 3. Получить список задач
curl http://localhost:8080/api/v1/todos

# 4. Отметить задачу как выполненную
curl -X PUT http://localhost:8080/api/v1/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"done": true}'

# 5. Удалить пользователя
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## Ошибки

Все ошибки возвращаются в формате `ErrorResponse` (application/json):

```json
{
  "error": "validation_error",
  "message": "Key: 'CreateTodoRequest.Title' Error:Field validation for 'Title' failed on the 'required' tag"
}
```

Типовые сценарии:

- **400 Bad Request** — некорректный JSON в теле запроса, невалидные данные (пустой `title`, некорректный `email`, превышение ограничений длины), нечисловой ID в пути, повторно используемый `email` пользователя (`error: "email_exists"`);
- **404 Not Found** — задача или пользователь с указанным ID не существует.

## Структура проекта

```
ai-assist-it/
├── main.go               # Точка входа: роутинг, Swagger UI, запуск сервера
├── internal/
│   ├── handlers/         # HTTP-хендлеры (todo.go, user.go), in-memory-хранилище
│   └── models/           # Модели данных (User, Todo, DTO запросов, SuccessResponse, ErrorResponse)
└── docs/                 # Сгенерированная Swagger-документация
    ├── docs.go
    ├── swagger.json
    └── swagger.yaml
```

Данные хранятся в структурах `map` в памяти обработчиков и защищены мьютексами для безопасной конкурентной работы. После перезапуска сервера все данные теряются.

## Проверка работы

1. Запустите сервер: `go run main.go`
2. Откройте Swagger UI и проверьте все эндпоинты через кнопку **Try it out**
3. Протестируйте запросы через `curl` (примеры выше)

## Лицензия

Проект распространяется под лицензией [MIT](LICENSE).

## Контакты

Автор: KAVRUS-engineer — 4080484@mail.ru
