package domain

import "time"

type User struct {
	ID uint `json:"id"`
	Register
	CreatedAt time.Time `json:"created_at"`
}

type Register struct {
	Username string `json:"username"`
	Login
}

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

