package handlers

import (
	"encoding/json"
	"firstapi/internal/models"
	"firstapi/internal/storage"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type TodoHandler struct {
	store storage.TodoStorage
}

func NewTodoHandler(store *storage.TodoStorage) *TodoHandler {
	return &TodoHandler{store: *store}
}

func (u *TodoHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	todos, err := u.store.GetAll()
	if err != nil {
		http.Error(w, "Unable to get todos", http.StatusInternalServerError)
	}
	data, error := json.Marshal(todos)
	if error != nil {
		http.Error(w, "Unable to return todos", http.StatusInternalServerError)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}
}

func (u *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.TodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	error := u.store.CreateTodo(req)
	if error != nil {
		http.Error(w, error.Error(), http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusCreated)
	}
}
func (u *TodoHandler) Update(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)
	var req models.TodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	error := u.store.UpdateTodo(req, id)
	if error != nil {
		http.Error(w, "Unable to update todo", http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
func (u *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)
	if error := u.store.DeleteTodo(id); error != nil {
		http.Error(w, "Unable to delete todo", http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
