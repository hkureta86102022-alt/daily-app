package handler

import (
	"All-App/model"
	"All-App/repository"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"net/http"

	"strconv"
	"time"
)

type Handler struct {
	repo repository.TodoRepository
}

func NewHandler(repo repository.TodoRepository) *Handler {
	return &Handler{repo: repo}

}
func (h *Handler) GetTodos(w http.ResponseWriter, r *http.Request) {
	idstr := r.URL.Query().Get("id")
	if idstr == "" {
		http.Error(w, "Error:Badrequest", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "Error:Atoi", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	var todo model.Todo
	todo, err = h.repo.GetTodo(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "Timeout", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "Failed to get todos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	if err = json.NewEncoder(w).Encode(model.TodoResponse{
		StatusCode:   http.StatusOK,
		Message:      "SuccessFully",
		ResponseJSON: todo,
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	todos, err := h.repo.List(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "Timeout", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "Failed to list todos", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	if err = json.NewEncoder(w).Encode(model.TodoResponse{
		StatusCode:   http.StatusOK,
		Message:      "SUccessFully",
		ResponseJSON: todos,
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) CreateTodos(w http.ResponseWriter, r *http.Request) {

	var todos model.Todo
	if err := json.NewDecoder(r.Body).Decode(&todos); err != nil {
		msg := fmt.Sprintf("Error:%v", err)
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err := h.repo.CreateTodo(ctx, &todos)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "Timeout", http.StatusGatewayTimeout)
			return
		}

		http.Error(w, "Failed to create todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	if err := json.NewEncoder(w).Encode(model.TodoResponse{
		StatusCode:   http.StatusOK,
		Message:      "SuccessFully create Todo",
		ResponseJSON: &todos,
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) DeleteTodos(w http.ResponseWriter, r *http.Request) {
	idstr := r.URL.Query().Get("id")
	if idstr == "" {
		http.Error(w, "Error:Badrequest", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.Error(w, "Error:Atoi", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err = h.repo.DeleteTodo(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "Timeout", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "Failed to Delete todos", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-type", "application/json")
	if err := json.NewEncoder(w).Encode(model.TodoResponse{
		StatusCode: http.StatusOK,
		Message:    "SuccessFully Delete Todo",
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return

	}

}
func (h *Handler) UpdateTodos(w http.ResponseWriter, r *http.Request) {
	var todos model.Todo
	if err := json.NewDecoder(r.Body).Decode(&todos); err != nil {
		msg := fmt.Sprintf("Error:%v", err)
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	err := h.repo.UpdateTodo(ctx, todos)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "todo not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, "Timeout", http.StatusGatewayTimeout)
			return
		}

		http.Error(w, "Failed to Update todo", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-type", "application/json")
	if err := json.NewEncoder(w).Encode(model.TodoResponse{
		StatusCode:   http.StatusOK,
		Message:      "SuccessFully Update Todo",
		ResponseJSON: todos,
	}); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}
