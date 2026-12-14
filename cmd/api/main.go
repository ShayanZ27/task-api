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

type application struct {
	taskHandler *task.Handler
	authHandler *auth.Handler
	jwtSecret   string
}

func main() {
	_ = godotenv.Load()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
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

	taskStore := task.NewPostgresStore(pool)
	if err := taskStore.InitSchema(ctx); err != nil {
		log.Fatal("unable to initialize task schema:", err)
	}
	taskHandler := task.NewHandler(taskStore)

	authStore := auth.NewStore(pool)
	if err := authStore.InitSchema(ctx); err != nil {
		log.Fatal("unable to initialize auth schema:", err)
	}
	authHandler := auth.NewHandler(authStore, jwtSecret)
	
	app := &application{
		taskHandler: taskHandler,
		authHandler: authHandler,
		jwtSecret:   jwtSecret,
	}

	PORT := 8080
	srv := &http.Server{
		Addr: fmt.Sprintf(":%v", PORT),
		Handler: app.routes(),
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Server listening on http://localhost:%v\n", PORT)
	log.Fatal(srv.ListenAndServe())
}