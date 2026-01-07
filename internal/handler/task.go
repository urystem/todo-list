package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"todo-list/internal/domain"
)

type taskResponse struct {
	ID      uint
	Message string
}

func (h *handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtxKey).(uint)
	if !ok {
		errorWrite(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}
	task := new(domain.TaskReq)
	err := json.NewDecoder(r.Body).Decode(task)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = validateTask(task)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	id, err := h.use.CreateTask(r.Context(), userID, task)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}
	res := &taskResponse{
		ID:      id,
		Message: "task created",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

