package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"todoapp/backend/internal/domain"
	"todoapp/backend/internal/middleware"
	"todoapp/backend/internal/repository"
	"todoapp/backend/internal/service"
)

type TodoHandler struct {
	svc service.TodoService
}

func NewTodoHandler(svc service.TodoService) *TodoHandler {
	return &TodoHandler{svc: svc}
}

func (h *TodoHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	path := r.URL.Path
	switch {
	case path == "/healthz" && r.Method == http.MethodGet:
		h.healthz(w)
	case path == "/readyz" && r.Method == http.MethodGet:
		h.readyz(w, r)
	case path == "/api/v1/todos" && r.Method == http.MethodGet:
		h.list(w, r)
	case path == "/api/v1/todos" && r.Method == http.MethodPost:
		h.create(w, r)
	case strings.HasPrefix(path, "/api/v1/todos/"):
		h.handleTodoByID(w, r)
	default:
		middleware.WriteError(w, http.StatusNotFound, "route not found")
	}
}

func (h *TodoHandler) handleTodoByID(w http.ResponseWriter, r *http.Request) {
	idPart := strings.TrimPrefix(r.URL.Path, "/api/v1/todos/")
	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.get(w, r, id)
	case http.MethodPut:
		h.update(w, r, id)
	case http.MethodDelete:
		h.delete(w, r, id)
	default:
		middleware.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *TodoHandler) healthz(w http.ResponseWriter) {
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *TodoHandler) readyz(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Ready(r.Context()); err != nil {
		middleware.WriteError(w, http.StatusServiceUnavailable, "database not ready")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *TodoHandler) list(w http.ResponseWriter, r *http.Request) {
	todos, err := h.svc.ListTodos(r.Context())
	if err != nil {
		middleware.WriteError(w, http.StatusInternalServerError, "failed to list todos")
		return
	}
	middleware.WriteJSON(w, http.StatusOK, todos)
}

func (h *TodoHandler) get(w http.ResponseWriter, r *http.Request, id int64) {
	item, err := h.svc.GetTodo(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.WriteError(w, http.StatusNotFound, "todo not found")
			return
		}
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	middleware.WriteJSON(w, http.StatusOK, item)
}

func (h *TodoHandler) create(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateTodoInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	created, err := h.svc.CreateTodo(r.Context(), input)
	if err != nil {
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	middleware.WriteJSON(w, http.StatusCreated, created)
}

func (h *TodoHandler) update(w http.ResponseWriter, r *http.Request, id int64) {
	var input domain.UpdateTodoInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		middleware.WriteError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	updated, err := h.svc.UpdateTodo(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.WriteError(w, http.StatusNotFound, "todo not found")
			return
		}
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	middleware.WriteJSON(w, http.StatusOK, updated)
}

func (h *TodoHandler) delete(w http.ResponseWriter, r *http.Request, id int64) {
	err := h.svc.DeleteTodo(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.WriteError(w, http.StatusNotFound, "todo not found")
			return
		}
		middleware.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func setCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}
