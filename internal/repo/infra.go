package repo

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type todoRepo struct {
	db *pgxpool.Pool
}

// func NewRideRepo(ctx context.Context) (*todoRepo, error) {
// 	dsn := fmt.Sprintf(
// 		"postgresql://%s:%s@%s:%d/%s",
// 		cfg.User,
// 		cfg.Password,
// 		cfg.Host,
// 		cfg.Port,
// 		cfg.Database,
// 	)
// 	return &todoRepo{
// 		db: pool,
// 	}, nil
// }
