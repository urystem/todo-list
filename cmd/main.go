package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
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

	logger.Info("start the server")
	http.ListenAndServe(fmt.Sprintf(":%d", cfg.Server.Port), mux)
	// server := http.Server{
	// 	Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
	// 	Handler: mux,
	// }

}
