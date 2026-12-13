package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"tasks-apis/internal/auth"
	"tasks-apis/internal/task"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[LOG] --> Started %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("[LOG] <-- Finished %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("unable to create db pool:", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("unable to connect to postgres:", err)
	}

	store := task.NewPostgresStore(pool)
	if err := store.InitSchema(ctx); err != nil {
		log.Fatal("unable to initialize schema:", err)
	}

	h := task.NewHandler(store)

	mux := http.NewServeMux()
	
	mux.HandleFunc("GET /tasks", h.ListTasks)
	mux.HandleFunc("GET /tasks/{id}", h.GetTask)

	mux.Handle("POST /tasks", auth.Authenticate(http.HandlerFunc(h.CreateTask)))
	mux.Handle("PATCH /tasks/{id}", auth.Authenticate(http.HandlerFunc(h.UpdateTask)))
	mux.Handle("DELETE /tasks/{id}", auth.Authenticate(http.HandlerFunc(h.DeleteTask)))

	PORT := 8080

	srv := &http.Server{
		Addr: fmt.Sprintf(":%v", PORT),
		Handler: loggingMiddleware(mux),
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server listening on http://localhost:%v\n", PORT)
	log.Fatal(srv.ListenAndServe())
}