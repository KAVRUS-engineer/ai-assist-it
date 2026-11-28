package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"api-doc-example/internal/models"
)

var validate = validator.New()

type TodoHandler struct {
	mu     sync.RWMutex
	todos  map[int]models.Todo
	nextID int
}

func NewTodoHandler() *TodoHandler {
	return &TodoHandler{
		todos:  make(map[int]models.Todo),
		nextID: 1,
	}
}

// writeError возвращает ошибку в формате models.ErrorResponse (application/json).
func (h *TodoHandler) writeError(w http.ResponseWriter, status int, err, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(models.ErrorResponse{
		Error:   err,
		Message: msg,
	})
}

// ListTodos godoc
// @Summary Получить список задач
// @Description Возвращает все задачи, хранящиеся в памяти приложения
// @Tags todos
// @Produce json
// @Success 200 {object} models.SuccessResponse "Список всех задач (data — массив задач)"
// @Router /api/v1/todos [get]
func (h *TodoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	todos := make([]models.Todo, 0, len(h.todos))
	for _, todo := range h.todos {
		todos = append(todos, todo)
	}
	h.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    todos,
	})
}

// GetTodo godoc
// @Summary Получить задачу по ID
// @Description Возвращает задачу с указанным идентификатором
// @Tags todos
// @Produce json
// @Param id path int true "ID задачи"
// @Success 200 {object} models.SuccessResponse "Данные задачи (data — задача)"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [get]
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.RLock()
	todo, exists := h.todos[id]
	h.mu.RUnlock()
	if !exists {
		h.writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    todo,
	})
}

// CreateTodo godoc
// @Summary Создать новую задачу
// @Description Создаёт задачу на основе переданных данных
// @Tags todos
// @Accept json
// @Produce json
// @Param todo body models.CreateTodoRequest true "Данные новой задачи"
// @Success 201 {object} models.SuccessResponse "Созданная задача (data — задача)"
// @Failure 400 {object} models.ErrorResponse "Некорректный запрос"
// @Router /api/v1/todos [post]
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_json", "Невалидный запрос")
		return
	}
	if err := validate.Struct(req); err != nil {
		h.writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	h.mu.Lock()
	todo := models.Todo{
		ID:          h.nextID,
		UserID:      req.UserID,
		Title:       req.Title,
		Description: req.Description,
		Done:        req.Done,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	h.todos[h.nextID] = todo
	h.nextID++
	h.mu.Unlock()

	log.Printf("Создана новая задача: %+v", todo)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    todo,
	})
}

// UpdateTodo godoc
// @Summary Обновить задачу
// @Description Обновляет данные задачи с указанным идентификатором
// @Tags todos
// @Accept json
// @Produce json
// @Param id path int true "ID задачи"
// @Param todo body models.UpdateTodoRequest true "Новые данные задачи"
// @Success 200 {object} models.SuccessResponse "Обновлённая задача (data — задача)"
// @Failure 400 {object} models.ErrorResponse "Некорректный запрос"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [put]
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	var req models.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid_json", "Невалидный запрос")
		return
	}
	if err := validate.Struct(req); err != nil {
		h.writeError(w, http.StatusBadRequest, "validation_error", err.Error())
		return
	}

	h.mu.Lock()
	todo, exists := h.todos[id]
	if !exists {
		h.mu.Unlock()
		h.writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Done != nil {
		todo.Done = *req.Done
	}
	todo.UpdatedAt = time.Now()
	h.todos[id] = todo
	h.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.SuccessResponse{
		Success: true,
		Data:    todo,
	})
}

// DeleteTodo godoc
// @Summary Удалить задачу
// @Description Удаляет задачу с указанным идентификатором
// @Tags todos
// @Produce json
// @Param id path int true "ID задачи"
// @Success 204 "Задача удалена"
// @Failure 400 {object} models.ErrorResponse "Неверный ID"
// @Failure 404 {object} models.ErrorResponse "Задача не найдена"
// @Router /api/v1/todos/{id} [delete]
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "bad_request", "Неверный ID")
		return
	}

	h.mu.Lock()
	if _, exists := h.todos[id]; !exists {
		h.mu.Unlock()
		h.writeError(w, http.StatusNotFound, "not_found", "Задача не найдена")
		return
	}
	delete(h.todos, id)
	h.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}
