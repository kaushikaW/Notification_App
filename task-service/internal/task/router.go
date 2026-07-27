package task

import (
	"github.com/go-chi/chi/v5"

	"journal_app/internal/auth"
)

func TaskRoutes(
	handler *TaskHandler,
	jwtSecret string,
) chi.Router {

	r := chi.NewRouter()


	r.Use(
		auth.JWTMiddleware(jwtSecret),
	)


	r.Post("/", handler.CreateTask)

	r.Get("/", handler.GetTasks)

	r.Get("/{id}", handler.GetTask)

	return r
}