package task

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) InitSchema(ctx context.Context) error {
	query := 
	`CREATE TABLE IF NOT EXISTS tasks (
		id         SERIAL PRIMARY KEY,
		owner_id   TEXT NOT NULL,
		title      TEXT NOT NULL,
		done       BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`
	
	_, err := s.pool.Exec(ctx, query)

	if err != nil {
		return fmt.Errorf("Tasks InitSchema: %w", err)
	}
	return nil
}

func (s *PostgresStore) Create(ctx context.Context, ownerID, title string) (Task, error) {
	query := 
	`INSERT INTO tasks (owner_id, title)
	VALUES ($1, $2)
	RETURNING id, owner_id, title, done, created_at`

	row := s.pool.QueryRow(ctx, query, ownerID, title)

	t := Task{}
	err := row.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Done, &t.CreatedAt)

	if err != nil {
		return t, fmt.Errorf("Create: %w", err)
	}

	return t, nil
}

func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]Task, error) {
	query := 
	`SELECT id, owner_id, title, done, created_at
	FROM tasks`

	conditions := []string{}
	args := []any{}

	if filter.Done != nil {
		args = append(args, *filter.Done)
		conditions = append(conditions, fmt.Sprintf("done = $%d", len(args)))
	}
	if filter.Search != "" {
		args = append(args, "%" + filter.Search + "%")
		conditions = append(conditions, fmt.Sprintf("title ILIKE $%d", len(args)))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY id ASC"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return []Task{}, fmt.Errorf("List: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		t := Task{}
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("List scan: %w", err)
		}
		tasks = append(tasks, t)
	}

	err = rows.Err()
	if err != nil {
		return tasks, fmt.Errorf("List: %w", err)
	}

	return tasks, nil
}

func (s *PostgresStore) GetByID(ctx context.Context, id int) (Task, error) {
	query := 
	`SELECT id, owner_id, title, done, created_at
	FROM tasks
	WHERE id = $1`

	row := s.pool.QueryRow(ctx, query, id)

	t := Task{}
	err := row.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Done, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return t, fmt.Errorf("GetByID: %w", ErrNotFound)
	} else if err != nil {
		return t, fmt.Errorf("GetByID: %w", err)
	}

	return t, nil
}

func (s *PostgresStore) Update(ctx context.Context, id int, req UpdateTaskReq) (Task, error) {
	query := 
	`UPDATE tasks
	SET title = COALESCE($1, title),
		done  = COALESCE($2, done)
	WHERE id = $3
	RETURNING id, owner_id, title, done, created_at`

	t := Task{}
	err := s.pool.QueryRow(ctx, query, req.Title, req.Done, id).Scan(&t.ID, &t.OwnerID, &t.Title, &t.Done, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return t, fmt.Errorf("Update: %w", ErrNotFound)
	} else if err != nil {
		return t, fmt.Errorf("Update: %w", err)
	}

	return t, nil
}

func (s *PostgresStore) Delete(ctx context.Context, id int) error {
	query := 
	`DELETE FROM tasks
	WHERE id = $1`

	tag, err := s.pool.Exec(ctx, query, id)

	if err != nil {
		return fmt.Errorf("Delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("Delete: %w", ErrNotFound)
	}

	return nil
}