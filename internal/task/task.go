package task

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("task not found")

type Task struct {
	ID          int          `json:"id"`
	OwnerID		string		 `json:"owner_id"`
	Title       string		 `json:"title"`
	Done        bool		 `json:"done"`
	CreatedAt   time.Time	 `json:"created_at"`
}

type TaskStore interface {
	Create(ctx context.Context, ownerID, title string) (Task, error)
	List(ctx context.Context, filter ListFilter) ([]Task, error)
	GetByID(ctx context.Context, id int) (Task, error)
	Update(ctx context.Context, id int, req UpdateTaskReq) (Task, error)
	Delete(ctx context.Context, id int) error
}

type CreateTaskReq struct {
	Title 		string		 `json:"title"`
}

type UpdateTaskReq struct {
	Title		*string		 `json:"title"`
	Done		*bool		 `json:"done"`
}

type ListFilter struct {
	Done		*bool
	Search		string
}