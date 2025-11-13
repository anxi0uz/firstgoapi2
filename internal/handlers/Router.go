package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(user *UserHandler, todo *TodoHandler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/todos", func(r chi.Router) {
		r.Get("/", todo.GetAll)
		r.Post("/", todo.Create)
		r.Put("/{id}", todo.Update)
		r.Delete("/{id}", todo.Delete)
	})
	r.Route("/users", func(r chi.Router) {
		r.Get("/", user.GetAll)
		r.Post("/", user.Create)
		r.Put("/{id}", user.Update)
		r.Delete("/{id}", user.Delete)
	})
	return r
}
