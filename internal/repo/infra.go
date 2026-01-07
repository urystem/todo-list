package repo

import (
	"context"
	"fmt"
	"todo-list/pkg"

	"github.com/jackc/pgx/v5/pgxpool"
)

type todoRepo struct {
	pool *pgxpool.Pool
}

func NewRideRepo(ctx context.Context, cfg pkg.DatabaseCfg) (*todoRepo, error) {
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

