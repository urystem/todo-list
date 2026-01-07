package service

import (
	"log/slog"
	"todo-list/internal/repo"
)

type Service struct {
	logger slog.Logger
	db     repo.ToDoRepoInterface
}

func NewService(logger slog.Logger, db repo.ToDoRepoInterface) *Service {
	return &Service{
		logger,
		db,
	}
}
