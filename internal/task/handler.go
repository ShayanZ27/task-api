package task

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"tasks-apis/internal/auth"
)

type Handler struct {
	store *Store
}

func NewHandler(s *Store) *Handler {
	return &Handler{store: s}
}

type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data"`
}

type ErrorResponse struct {
	Success bool	`json:"success"`
	Error	string	`json:"error"`
}

func writeJSON[T any](w http.ResponseWriter, status int, data T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse[T]{
		Success: true,
		Data: data,
	})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Success: false,
		Error: msg,
	})
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusForbidden, "you are unauthorised")
		return
	}

	var req CreateTaskReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "title cannot be empty")
		return
	}

	data := h.store.Create(u.ID, title)
	writeJSON(w, http.StatusCreated, data)
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var filter ListFilter

	if doneStr := q.Get("done"); doneStr != "" {
		b, err := strconv.ParseBool(doneStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid done query parameter")
			return
		}
		filter.Done = &b
	}

	filter.Search = strings.TrimSpace(q.Get("search"))

	tasks := h.store.List(filter)
	writeJSON(w, http.StatusOK, tasks)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)

	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	} 

	writeJSON(w, http.StatusOK, t)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusForbidden, "you are unauthorised")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	if t.OwnerID != u.ID && u.Role != "admin" {
		writeError(w, http.StatusForbidden, "forbidden: you do not own this task")
    	return
	}

	var req UpdateTaskReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err = dec.Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			writeError(w, http.StatusBadRequest, "title cannot be empty")
			return
		}
		req.Title = &title
	}

	t, err = h.store.Update(id, req)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	writeJSON(w, http.StatusOK, t)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusForbidden, "you are unauthorised")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	if t.OwnerID != u.ID && u.Role != "admin" {
		writeError(w, http.StatusForbidden, "forbidden: you do not own this task")
    	return
	}

	err = h.store.Delete(id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}