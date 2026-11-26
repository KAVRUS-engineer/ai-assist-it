package models

import "time"

// User — пользователь системы.
type User struct {
	// Уникальный идентификатор пользователя.
	ID int `json:"id"`
	// Email пользователя, уникальный.
	Email string `json:"email"`
	// Имя пользователя.
	Name string `json:"name"`
	// Дата и время создания записи.
	CreatedAt time.Time `json:"created_at"`
}

// CreateUserRequest — тело запроса для создания пользователя.
type CreateUserRequest struct {
	// Email пользователя (обязательно, должен быть валидным адресом).
	Email string `json:"email" validate:"required,email"`
	// Имя пользователя (обязательно, до 100 символов).
	Name string `json:"name" validate:"required,max=100"`
}

// UpdateUserRequest — тело запроса для обновления пользователя.
// Поля указатели: nil означает «поле не изменять».
type UpdateUserRequest struct {
	// Новый email (необязательно, должен быть валидным адресом).
	Email *string `json:"email" validate:"omitempty,email"`
	// Новое имя (необязательно, до 100 символов).
	Name *string `json:"name" validate:"omitempty,max=100"`
}

// ErrorResponse — формат ответа при ошибке.
type ErrorResponse struct {
	// Короткое описание ошибки.
	Error string `json:"error"`
	// Подробное сообщение об ошибке.
	Message string `json:"message"`
}

// SuccessResponse — формат успешного ответа.
type SuccessResponse struct {
	// Признак успешного выполнения.
	Success bool `json:"success"`
	// Полезная нагрузка (объект или список).
	Data interface{} `json:"data,omitempty"`
}
