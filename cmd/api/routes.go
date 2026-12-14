package main

import (
	"net/http"
	"tasks-apis/internal/auth"
)


func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	authMiddleware := auth.Authenticate(app.jwtSecret)

	mux.HandleFunc("POST /auth/register", app.authHandler.Register)
	mux.HandleFunc("POST /auth/login", app.authHandler.Login)

	mux.HandleFunc("GET /tasks", app.taskHandler.ListTasks)
	mux.HandleFunc("GET /tasks/{id}", app.taskHandler.GetTask)
	mux.Handle("POST /tasks", authMiddleware(http.HandlerFunc(app.taskHandler.CreateTask)))
	mux.Handle("PATCH /tasks/{id}", authMiddleware(http.HandlerFunc(app.taskHandler.UpdateTask)))
	mux.Handle("DELETE /tasks/{id}", authMiddleware(http.HandlerFunc(app.taskHandler.DeleteTask)))

	return loggingMiddleware(mux)
}