package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"todo-list/internal/domain"
)

type myErr struct {
	ErrStr string `json:"error"`
}

func errorWrite(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	msg := &myErr{
		ErrStr: err.Error(),
	}
	json.NewEncoder(w).Encode(msg)
}

func validateRegister(user *domain.Register) error {
	if user == nil {
		return errors.New("user is nil")
	}

	// ===== Username =====
	user.Username = strings.TrimSpace(user.Username)
	if user.Username == "" {
		return errors.New("username is required")
	}
	if len(user.Username) < 3 || len(user.Username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}

	return validateLogin(&user.Login)
}

func validateLogin(user *domain.Login) error {
	if user == nil {
		return errors.New("user is nil")
	}
	// ===== Email =====
	user.Email = strings.TrimSpace(user.Email)
	if user.Email == "" {
		return errors.New("email is required")
	}
	if _, err := mail.ParseAddress(user.Email); err != nil {
		return errors.New("invalid email format")
	}

	// ===== Password =====
	user.Password = strings.TrimSpace(user.Password)
	if len(user.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

func validateTask(task *domain.TaskReq) error {
	task.Title = strings.TrimSpace(task.Title)
	if task.Title == "" {
		return errors.New("title is required")
	}
	return nil
}
