package task

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"tasks-apis/internal/auth"
	"tasks-apis/internal/httpx"
)

type Handler struct {
	store *Store
}

func NewHandler(s *Store) *Handler {
	return &Handler{store: s}
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "you are unauthorised")
		return
	}

	var req CreateTaskReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&req)

	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		httpx.WriteError(w, http.StatusBadRequest, "title cannot be empty")
		return
	}

	data := h.store.Create(u.ID, title)
	httpx.WriteJSON(w, http.StatusCreated, data)
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var filter ListFilter

	if doneStr := q.Get("done"); doneStr != "" {
		b, err := strconv.ParseBool(doneStr)
		if err != nil {
			httpx.WriteError(w, http.StatusBadRequest, "invalid done query parameter")
			return
		}
		filter.Done = &b
	}

	filter.Search = strings.TrimSpace(q.Get("search"))

	tasks := h.store.List(filter)
	httpx.WriteJSON(w, http.StatusOK, tasks)
}

func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)

	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	} 

	httpx.WriteJSON(w, http.StatusOK, t)
}

func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "you are unauthorised")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	if t.OwnerID != u.ID && u.Role != "admin" {
		httpx.WriteError(w, http.StatusForbidden, "forbidden: you do not own this task")
    	return
	}

	var req UpdateTaskReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err = dec.Decode(&req)

	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			httpx.WriteError(w, http.StatusBadRequest, "title cannot be empty")
			return
		}
		req.Title = &title
	}

	t, err = h.store.Update(id, req)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	httpx.WriteJSON(w, http.StatusOK, t)
}

func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	u, ok := auth.UserFromContext(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "you are unauthorised")
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	t, err := h.store.GetByID(id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	if t.OwnerID != u.ID && u.Role != "admin" {
		httpx.WriteError(w, http.StatusForbidden, "forbidden: you do not own this task")
    	return
	}

	err = h.store.Delete(id)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}