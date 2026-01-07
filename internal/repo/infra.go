package repo

import (
	"context"
	"fmt"
	"todo-list/internal/domain"
	"todo-list/pkg"

	"github.com/jackc/pgx/v5/pgxpool"
)

type todoRepo struct {
	pool *pgxpool.Pool
}

type ToDoRepoInterface interface {
	RegisterUser(ctx context.Context, user *domain.Register) (uint, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	CreateTask(ctx context.Context, userID uint, task *domain.TaskReq) (uint, error)
	GetTasksByUser(ctx context.Context, userID uint) ([]*domain.Task, error)
	UpdateTaskStatus(ctx context.Context, userID, taskID uint, status string) error
	DeleteTask(ctx context.Context, userID, taskID uint) error
	CloseDB(ctx context.Context)
}

func NewRideRepo(ctx context.Context, cfg pkg.DatabaseCfg) (ToDoRepoInterface, error) {
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%d/%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	return &todoRepo{
		pool: db,
	}, db.Ping(ctx)
}

func (db *todoRepo) CloseDB(_ context.Context) {
	db.pool.Close()
}
