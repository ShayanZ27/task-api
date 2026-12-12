package task

import (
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