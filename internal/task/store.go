package task

import (
	"fmt"
	"strings"
	"sync"
	"time"
	"context"
)

type Store struct {
	mu		sync.RWMutex
	tasks	map[int]Task
	nextID	int
}

func NewStore() *Store {
	return &Store{
		tasks: make(map[int]Task),
		nextID: 1,
	}
}

func (s *Store) Create(ctx context.Context, ownerID, title string) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := Task{
		ID: s.nextID,
		OwnerID: ownerID,
		Title: title,
		Done: false,
		CreatedAt: time.Now(),
	}

	s.tasks[t.ID] = t
	s.nextID++

	return t, nil
}

func (s *Store) List(ctx context.Context, filter ListFilter) ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Task, 0, len(s.tasks))
	subst := strings.ToLower(filter.Search)

	for _, t := range s.tasks {
		if filter.Done != nil && t.Done != *filter.Done {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(t.Title), subst) {
			continue
		}
		list = append(list, t)
	}

	return list, nil
}

func (s *Store) GetByID(ctx context.Context, id int) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]

	if !ok {
		return t, fmt.Errorf("Error in GetByID: %w", ErrNotFound)
	}

	return t, nil
}

func (s *Store) Update(ctx context.Context, id int, req UpdateTaskReq) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]

	if !ok {
		return t, fmt.Errorf("Error in Update: %w", ErrNotFound)
	}

	if req.Title != nil {
		t.Title = *req.Title
	}
	if req.Done != nil {
		t.Done = *req.Done
	}

	s.tasks[id] = t
	return t, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.tasks[id]

	if !ok {
		return fmt.Errorf("Error in Delete: %w", ErrNotFound)
	}

	delete(s.tasks, id)
	return nil
}