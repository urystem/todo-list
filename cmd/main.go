package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"todo-list/internal/handler"
	"todo-list/internal/repo"
	"todo-list/internal/service"
	"todo-list/pkg"

	"github.com/subosito/gotenv"
)

func main() {
	logger := pkg.CustomSlog(os.Stdout)

	// Загружаем .env файл (можно пропустить, если env уже заданы)
	gotenv.Load()
	cfg, err := pkg.LoadConfig()
	if err != nil {
		logger.Error("cannot get config", "error", err)
		os.Exit(1)
	}

	db, err := repo.NewRideRepo(context.Background(), cfg.Database)
	if err != nil {
		logger.Error("cannot create db", "error", err)
		os.Exit(1)
	}

	service := service.NewService(*logger, db)

	middleware := handler.JWTMiddleware

	handler := handler.NewHandler(*service, cfg.JWT.SecretKey, cfg.JWT.TTL)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", handler.Register)
	mux.HandleFunc("POST /login", handler.Login)

	mux.Handle("POST /task", middleware(http.HandlerFunc(handler.CreateTask), cfg.JWT.TTL, cfg.JWT.SecretKey))
	mux.Handle("GET /tasks", middleware(http.HandlerFunc(handler.ListTasks), cfg.JWT.TTL, cfg.JWT.SecretKey))
	mux.Handle("POST /tasks/{id}/start", middleware(http.HandlerFunc(handler.StartTask), cfg.JWT.TTL, cfg.JWT.SecretKey))
	mux.Handle("POST /tasks/{id}/complete", middleware(http.HandlerFunc(handler.FinishTask), cfg.JWT.TTL, cfg.JWT.SecretKey))
	mux.Handle("DELETE /tasks/{id}", middleware(http.HandlerFunc(handler.DeleteTask), cfg.JWT.TTL, cfg.JWT.SecretKey))

	logger.Info("start the server")
	http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.Port), mux)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: mux,
	}

	// канал для сигналов
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// запускаем сервер в отдельной горутине
	go func() {
		logger.Info(fmt.Sprintf("server started on port: %d", cfg.Server.Port))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server closed", "error", err)
		}
	}()

	// ждём сигнала
	<-quit
	logger.Info("shutting down server...")

	// создаём контекст с timeout для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// останавливаем HTTP сервер
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server shutdown failed", "error", err)
		return
	}
	
	db.CloseDB(ctx)
	logger.Info("server exited gracefully")
}

