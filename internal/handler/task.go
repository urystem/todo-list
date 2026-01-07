package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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
		errorWrite(w, http.StatusInternalServerError, err)
		return
	}
	res := &taskResponse{
		ID:      id,
		Message: "task created",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(res)
}

func (h *handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtxKey).(uint)
	if !ok {
		errorWrite(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	tasks, err := h.use.GetAllTasks(r.Context(), userID)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func (h *handler) StartTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtxKey).(uint)
	if !ok {
		errorWrite(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = h.use.StartTask(r.Context(), userID, uint(id))
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}
	res := &taskResponse{
		ID:      uint(id),
		Message: "Task is in_progress",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *handler) FinishTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtxKey).(uint)
	if !ok {
		errorWrite(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = h.use.CompleteTask(r.Context(), userID, uint(id))
	if err != nil {
		if errors.Is(err, domain.ErrWrongStatus) {
			errorWrite(w, http.StatusBadRequest, err)
		} else if errors.Is(err, domain.ErrNotFoundOrNotOwned) {
			errorWrite(w, http.StatusNotFound, err)
		} else {
			errorWrite(w, http.StatusInternalServerError, err)
		}
		return
	}

	res := &taskResponse{
		ID:      uint(id),
		Message: "Task is done",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(userCtxKey).(uint)
	if !ok {
		errorWrite(w, http.StatusInternalServerError, errors.New("internal error"))
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	err = h.use.DeleteTask(r.Context(), userID, uint(id))
	if err != nil {
		errorWrite(w, http.StatusBadRequest, err)
		return
	}

	res := &taskResponse{
		ID:      uint(id),
		Message: "Task is deleted",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
