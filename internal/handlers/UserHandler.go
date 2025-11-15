package handlers

import (
	"encoding/json"
	"firstapi/internal/models"
	"firstapi/internal/storage"
	"log"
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
		log.Println("Error:", err.Error())
	}

	data, error := json.Marshal(users)
	if error != nil {
		http.Error(w, "Unable to return users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

func (u *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		log.Println("Error:", err.Error())
	}

	err := u.store.CreateUser(req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
func (u *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)

	var req models.UserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		log.Println("Error:", err.Error())
	}

	err := u.store.UpdateUser(id, req.Name)
	if err != nil {
		http.Error(w, "Unable to update user", http.StatusInternalServerError)
		log.Println("Error:", err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
}
func (u *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idForUpdate := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idForUpdate)

	if error := u.store.DeleteUser(id); error != nil {
		http.Error(w, "Unable to delete user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)

}
