package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"todo-list/internal/domain"
	"todo-list/pkg"
)

type authResponse struct {
	ID    uint
	Token string
}

func (h *handler) Register(w http.ResponseWriter, r *http.Request) {
	user := new(domain.Register)
	err := json.NewDecoder(r.Body).Decode(user)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = validateRegister(user)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.use.Register(r.Context(), user)
	if err != nil {
		errorWrite(w, http.StatusInternalServerError, err)
		return
	}

	token, err := pkg.GenerateJWT(id, user.Username, h.secret, h.ttl)
	if err != nil {
		errorWrite(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	stu := &authResponse{
		ID:    id,
		Token: token,
	}
	json.NewEncoder(w).Encode(stu)
}

func (h *handler) Login(w http.ResponseWriter, r *http.Request) {
	login := new(domain.Login)
	err := json.NewDecoder(r.Body).Decode(login)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = validateLogin(login)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	user, err := h.use.Login(r.Context(), login)
	if err != nil {
		if errors.Is(err, domain.ErrNotFoundOrNotOwned) {
			errorWrite(w, http.StatusNotFound, err)
		} else {
			errorWrite(w, http.StatusInternalServerError, err)
		}
		return
	}

	token, err := pkg.GenerateJWT(user.ID, user.Username, h.secret, h.ttl)
	if err != nil {
		errorWrite(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	stu := &authResponse{
		ID:    user.ID,
		Token: token,
	}
	json.NewEncoder(w).Encode(stu)
}
