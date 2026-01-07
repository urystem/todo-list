package service

import (
	"context"
	"log/slog"
	"todo-list/internal/domain"
	"todo-list/internal/repo"
	"todo-list/pkg"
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

func (s *Service) Register(ctx context.Context, user *domain.Register) (uint, error) {
	hashPassword, err := pkg.HashPassword(user.Password)
	if err != nil {
		s.logger.Error("hashing password", "error", err)
		return 0, err
	}

	user.Password = hashPassword

	id, err := s.db.RegisterUser(ctx, user)
	if err != nil {
		s.logger.Error("register", "error", err)
		return 0, err
	}
	return id, nil
}

func (s *Service) Login(ctx context.Context, login *domain.Login) (*domain.User, error) {
	user, err := s.db.GetUserByEmail(ctx, login.Email)
	if err != nil {
		s.logger.Error("login", "error", err)
		return nil, err
	}

	err = pkg.CheckPassword(user.Password, login.Password)
	if err != nil {
		s.logger.Debug("login", "check password", err)
		return nil, err
	}
	return user, nil
}
