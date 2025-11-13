package handlers

import (
	"encoding/json"
	"firstapi/internal/models"
	"firstapi/internal/storage"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	store *storage.UserStorage
}

func NewUserHandler(st *storage.UserStorage) *UserHandler {
	return &UserHandler{store: st}
}

func (u *UserHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := u.store.GetAll()
	if err != nil {
		http.Error(w, "Unable to get users", http.StatusInternalServerError)
	}
	data, error := json.Marshal(users)
	if error != nil {
		http.Error(w, "Unable to return users", http.StatusInternalServerError)
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}
}

func (u *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	error := u.store.CreateUser(req.Name)
	if error != nil {
		http.Error(w, error.Error(), http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusCreated)
	}
}
func (u *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)
	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
	}
	error := u.store.UpdateUser(id, req.Name)
	if error != nil {
		http.Error(w, "Unable to update user", http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
func (u *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)
	if error := u.store.DeleteUser(id); error != nil {
		http.Error(w, "Unable to delete user", http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
