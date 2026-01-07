package domain

import "time"

type Task struct {
	ID     uint `json:"id"`
	UserID uint `json:"user_id"`
	TaskReq
	Status    string    `json:"status"` // например: "new", "in_progress", "done"
	CreatedAt time.Time `json:"created_at"`
}

type TaskReq struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"` // optional, пропускать если пусто
}
