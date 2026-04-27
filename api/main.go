package main

import (
	"log"
	"net/http"
	"time"

	"github.com/wascrashed/task-tracker-go/config"
	"github.com/wascrashed/task-tracker-go/internal/handler"
	"github.com/wascrashed/task-tracker-go/internal/repository"
	"github.com/wascrashed/task-tracker-go/internal/service"
)

func main() {
	// Подключаем базу данных до запуска HTTP-сервера.
	if err := config.ConnectDB(); err != nil {
		log.Fatalf("db connection failed: %v", err)
	}
	defer config.CloseDB()

	// Создаем слои приложения.
	taskRepo := repository.NewTaskRepository()
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	mux := http.NewServeMux()

	mux.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			taskHandler.ListTasks(w, r)
		case "POST":
			taskHandler.CreateTask(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			taskHandler.GetTask(w, r)
		case "PUT":
			taskHandler.UpdateTask(w, r)
		case "DELETE":
			taskHandler.DeleteTask(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("server started on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http server failed: %v", err)
	}
}
