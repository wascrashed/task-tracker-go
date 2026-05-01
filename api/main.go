package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wascrashed/task-tracker-go/config"
	"github.com/wascrashed/task-tracker-go/internal/handler"
	"github.com/wascrashed/task-tracker-go/internal/repository"
	"github.com/wascrashed/task-tracker-go/internal/service"
)

func main() {
	pool, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("db connection failed: %v", err)
	}
	defer pool.Close()

	taskRepo := repository.NewTaskRepository(pool)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)
	httpHandler := newHTTPHandler(taskHandler)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpHandler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Println("server started on :8080")
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
		return
	}

	log.Println("shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}

func newHTTPHandler(taskHandler *handler.TaskHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(http.MethodGet+" /tasks", taskHandler.ListTasks)
	mux.HandleFunc(http.MethodPost+" /tasks", taskHandler.CreateTask)
	mux.HandleFunc(http.MethodGet+" /tasks/{id}", taskHandler.GetTask)
	mux.HandleFunc(http.MethodPut+" /tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc(http.MethodPatch+" /tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc(http.MethodDelete+" /tasks/{id}", taskHandler.DeleteTask)

	return withRecovery(withRequestID(withAccessLog(mux)))
}

func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered request_id=%s method=%s path=%s panic=%v", requestIDFromHeader(r), r.Method, r.URL.Path, rec)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"internal server error"}}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := requestIDFromHeader(r)
		if requestID == "" {
			requestID = generateRequestID()
		}
		w.Header().Set("X-Request-ID", requestID)
		r.Header.Set("X-Request-ID", requestID)
		next.ServeHTTP(w, r)
	})
}

func withAccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("request_id=%s method=%s path=%s duration_ms=%d", requestIDFromHeader(r), r.Method, r.URL.Path, time.Since(start).Milliseconds())
	})
}

func requestIDFromHeader(r *http.Request) string {
	return r.Header.Get("X-Request-ID")
}

func generateRequestID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); 	 != nil {
		return time.Now().UTC().Format("20060102150405.000000000")
	}
	return hex.EncodeToString(b)
}
