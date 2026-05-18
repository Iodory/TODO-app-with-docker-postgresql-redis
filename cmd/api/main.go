package main

import (
	"TODO/internal/db"
	"TODO/internal/handler"
	"TODO/internal/repository/postgres"
	"TODO/internal/service"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	conn, err := db.CreateConnection(ctx)
	if err != nil {
		log.Fatal("failed to connect BD", err)
	}
	defer conn.Close(ctx)

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	rbd := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0,
	})

	if err := rbd.Ping(ctx).Err(); err != nil {
		log.Fatal("failed to connect redis")
	}

	taskRepo := postgres.NewTaskPostgresRepo(conn)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService, rbd)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	mux.HandleFunc("GET /tasks", taskHandler.GetAll)
	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetByID)
	mux.HandleFunc("PUT /tasks/{id}", taskHandler.Update)
	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.Delete)

	log.Print("server is running")
	if err := http.ListenAndServe(":5050", mux); err != nil {
		log.Fatal("failed to server up", err)
	}
}
