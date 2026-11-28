package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"api-doc-example/internal/models"
)

type UserHandler struct {
	mu     sync.RWMutex
	users  map[int]models.User
	nextID int
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		users:  make(map[int]models.User),
		nextID: 1,
	}
}

// writeError возвращает ошибку в формате models.ErrorResponse (application/json).
func (h *UserHandler) writeError(w http.ResponseWriter, status int, err, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(models.ErrorResponse{
		Error:   err,
		Message: msg,
	})
}

// ListUsers godoc
// @Summary Получить список пользователей
// @Description Возвращает всех пользователей, хранящихся в памяти приложения
// @Tags users
// @Produce json
// @Success 200 {object} models.SuccessResponse "Список пользователей (data — массив пользователей)"
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	users := make([]models.User, 0, len(h.users))
	for _, user := range h.users {
		users = append(users, user)
	}
	h.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    users,
	})
}

// GetUser godoc
// @Summary Получить пользователя по ID
// @Description Возвращает данные пользователя с указанным идентификатором
// @Tags users
// @Produce json
// @Param id path int true "ID пользователя"
// @Success 200 {object} models.SuccessResponse "Данные пользователя (data — пользователь)"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.RLock()
	user, exists := h.users[id]
	h.mu.RUnlock()

	if !exists {
		h.writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    user,
	})
}

// CreateUser godoc
// @Summary Создать нового пользователя
// @Description Создаёт пользователя на основе переданных данных
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.CreateUserRequest true "Данные пользователя"
// @Success 201 {object} models.SuccessResponse "Созданный пользователь (data — пользователь)"
// @Failure 400 {object} models.ErrorResponse "Некорректный запрос"
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_json", "Невалидный запрос")
		return
	}
	if err := validate.Struct(req); err != nil {
		h.writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	h.mu.Lock()
	for _, u := range h.users {
		if u.Email == req.Email {
			h.mu.Unlock()
			h.writeError(w, http.StatusBadRequest, "email_exists", "Email уже используется")
			return
		}
	}

	user := models.User{
		ID:        h.nextID,
		Email:     req.Email,
		Name:      req.Name,
		CreatedAt: time.Now(),
	}
	h.users[h.nextID] = user
	h.nextID++
	h.mu.Unlock()

	log.Printf("Создан новый пользователь: %+v", user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    user,
	})
}

// UpdateUser godoc
// @Summary Обновить данные пользователя
// @Description Обновляет данные пользователя по его ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "ID пользователя"
// @Param user body models.UpdateUserRequest true "Новые данные пользователя"
// @Success 200 {object} models.SuccessResponse "Обновлённый пользователь (data — пользователь)"
// @Failure 400 {object} models.ErrorResponse "Некорректный запрос"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_json", "Невалидный запрос")
		return
	}
	if err := validate.Struct(req); err != nil {
		h.writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	h.mu.Lock()
	user, exists := h.users[id]
	if !exists {
		h.mu.Unlock()
		h.writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}

	if req.Email != nil && *req.Email != user.Email {
		for _, u := range h.users {
			if u.ID != id && u.Email == *req.Email {
				h.mu.Unlock()
				h.writeError(w, http.StatusBadRequest, "email_exists", "Email уже используется")
				return
			}
		}
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.Name != nil {
		user.Name = *req.Name
	}

	h.users[id] = user
	h.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    user,
	})
}

// DeleteUser godoc
// @Summary Удалить пользователя
// @Description Удаляет пользователя с указанным ID
// @Tags users
// @Param id path int true "ID пользователя"
// @Success 204 "Пользователь удалён"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Пользователь не найден"
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.Lock()
	if _, exists := h.users[id]; !exists {
		h.mu.Unlock()
		h.writeError(w, http.StatusNotFound, "not_found", "Пользователь не найден")
		return
	}
	delete(h.users, id)
	h.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}
