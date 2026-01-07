package main

import (
	"context"
	"os"
	"todo-list/internal/repo"
	"todo-list/pkg"

	"github.com/subosito/gotenv"
)

func main() {
	logger := pkg.CustomSlog(os.Stdout)

	// Загружаем .env файл (можно пропустить, если env уже заданы)
	if err := gotenv.Load(); err != nil {
		logger.Error("cannot get env", "error", err)
	}
	cfg, err := pkg.LoadConfig()
	if err != nil {
		logger.Error("cannot get config", "error", err)
	}

	db, err := repo.NewRideRepo(context.Background(), cfg.Database)
	if err != nil {
		logger.Error("cannot create db", "error", err)
	}
	db.RegisterUser(context.Background(), nil)
}
