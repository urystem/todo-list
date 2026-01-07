package repo

import (
	"context"
	"database/sql"
	"todo-list/internal/domain"
)

func (db *todoRepo) CreateTask(ctx context.Context, userID uint, task *domain.TaskReq) (uint, error) {
	var taskID uint
	const query = `
		INSERT INTO tasks (user_id, title, description)
		VALUES ($1, $2, $3)
		RETURNING id
	`

	err := db.pool.QueryRow(ctx, query, userID, task.Title, task.Description).Scan(&taskID)
	if err != nil {
		return 0, err
	}

	return taskID, nil
}

func (db *todoRepo) GetTasksByUser(ctx context.Context, userID uint) ([]*domain.Task, error) {
	const query = `
		SELECT id, user_id, title, description, status, created_at
		FROM tasks
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		var t domain.Task
		var description sql.NullString

		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &description, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}

		// Преобразуем NULL в пустую строку
		if description.Valid {
			t.Description = description.String
		} else {
			t.Description = ""
		}

		tasks = append(tasks, &t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (db *todoRepo) UpdateTaskStatus(ctx context.Context, userID, taskID uint, status string) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var oldStatus string
	err = tx.QueryRow(ctx,
		`SELECT status FROM tasks WHERE id = $1`,
		taskID).Scan(&oldStatus)
	if err != nil {
		return err
	}

	if oldStatus == "done" ||
		oldStatus == status ||
		(oldStatus == "new" && status == "done") {
		return domain.ErrWrongStatus
	}

	const query = `
		UPDATE tasks
		SET status = $1
		WHERE id = $2 AND user_id = $3
	`

	res, err := tx.Exec(ctx, query, status, taskID, userID)
	if err != nil {
		return err
	}

	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrNotFoundOrNotOwned
	}

	return tx.Commit(ctx)
}

func (db *todoRepo) DeleteTask(ctx context.Context, userID, taskID uint) error {
	const query = `
		DELETE FROM tasks
		WHERE id = $1 AND user_id = $2
	`

	res, err := db.pool.Exec(ctx, query, taskID, userID)
	if err != nil {
		return err
	}

	rowsAffected := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrNotFoundOrNotOwned
	}
	return nil
}
