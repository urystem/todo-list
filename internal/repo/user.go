package repo

import (
	"context"
	"database/sql"
	"todo-list/internal/domain"
)

func (db *todoRepo) RegisterUser(ctx context.Context, user *domain.User) (uint, error) {

	// Вставляем пользователя в базу
	const query = `
		INSERT INTO users (username, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	err := db.pool.QueryRow(ctx, query,
		user.Username,
		user.Email,
		user.Password,
	).Scan(&user.ID)
	if err != nil {
		return 0, err
	}
	return user.ID, nil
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
		if err == sql.ErrNoRows {
			return nil, nil // пользователя нет
		}
		return nil, err
	}

	return &user, nil
}
