package models

import "time"

// Todo — задача в списке дел.
type Todo struct {
	// Уникальный идентификатор задачи.
	ID int `json:"id"`
	// Идентификатор пользователя-владельца задачи.
	UserID int `json:"user_id"`
	// Заголовок задачи.
	Title string `json:"title"`
	// Подробное описание задачи (может быть пустым).
	Description string `json:"description"`
	// Статус выполнения: true — выполнена.
	Done bool `json:"done"`
	// Дата и время создания задачи.
	CreatedAt time.Time `json:"created_at"`
	// Дата и время последнего обновления задачи.
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateTodoRequest — тело запроса для создания задачи.
type CreateTodoRequest struct {
	// Идентификатор пользователя-владельца (обязательно).
	UserID int `json:"user_id" validate:"required"`
	// Заголовок задачи (обязательно, до 200 символов).
	Title string `json:"title" validate:"required,max=200"`
	// Описание задачи (необязательно, до 1000 символов).
	Description string `json:"description" validate:"max=1000"`
	// Статус выполнения, по умолчанию false.
	Done bool `json:"done"`
}

// UpdateTodoRequest — тело запроса для обновления задачи.
// Поля — указатели: nil означает «поле не изменять».
type UpdateTodoRequest struct {
	// Новый заголовок (необязательно, до 200 символов).
	Title *string `json:"title" validate:"omitempty,max=200"`
	// Новое описание (необязательно, до 1000 символов).
	Description *string `json:"description" validate:"omitempty,max=1000"`
	// Новый статус выполнения (необязательно).
	Done *bool `json:"done"`
}
