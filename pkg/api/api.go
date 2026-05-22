package api

import (
	"github.com/go-chi/chi/v5"
)

func Init(r *chi.Mux) {
	r.Get("/api/nextdate", NextDayHandler)
	r.Post("/api/task", addTaskHandler)
	r.Get("/api/tasks", getTaskHandler)
	r.Get("/api/task/{id}", getTaskByIDHandler)
	r.Get("/api/task", getTaskByIDHandler)
	r.Put("/api/task/{id}", updateTaskHandler)
	r.Put("/api/task", updateTaskHandler)
	r.Post("/api/task/done", taskDoneHandler)
	r.Delete("/api/task", taskDeleteHandler)
}
