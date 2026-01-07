package service

import (
	"context"
	"todo-list/internal/domain"
)

func (s *Service) CreateTask(ctx context.Context, userID uint, task *domain.TaskReq) (uint, error) {
	id, err := s.db.CreateTask(ctx, userID, task)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Service) GetAllTasks(ctx context.Context, userID uint) ([]*domain.Task, error) {
	tasks, err := s.db.GetTasksByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *Service) StartTask(ctx context.Context, userID, taskID uint) error {
	return s.db.UpdateTaskStatus(ctx, userID, taskID, "in_progress")
}

func (s *Service) CompleteTask(ctx context.Context, userID, taskID uint) error {
	return s.db.UpdateTaskStatus(ctx, userID, taskID, "done")
}

func (s *Service) DeleteTask(ctx context.Context, userID, taskID uint) error {
	return s.db.DeleteTask(ctx, userID, taskID)
}
