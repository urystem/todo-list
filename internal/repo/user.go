package repo

import (
	"context"
	"todo-list/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (db *todoRepo) RegisterUser(ctx context.Context, user *domain.Register) (uint, error) {

	// Вставляем пользователя в базу
	const query = `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id uint
	err := db.pool.QueryRow(ctx, query,
		user.Username,
		user.Email,
		user.Password,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (db *todoRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User

	const query = `
		SELECT id, username, email, password_hash, created_at
		FROM users
		WHERE email = $1
	`

	err := db.pool.QueryRow(ctx, query, email).
		Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFoundOrNotOwned
		}
		return nil, err
	}

	return &user, nil
}
