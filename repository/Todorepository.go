package repository

import (
	"All-App/model"
	"context"
	"database/sql"
)

type TodoRepository interface {
	GetTodo(ctx context.Context, id int) (model.Todo, error)
	List(ctx context.Context) ([]model.Todo, error)
	DeleteTodo(ctx context.Context, id int) error
	UpdateTodo(ctx context.Context, m model.Todo) error
	CreateTodo(ctx context.Context, m *model.Todo) error
}

type DBInfo struct {
	db *sql.DB
}

func NewRepository(conn *sql.DB) *DBInfo {
	return &DBInfo{db: conn}
}

func (r *DBInfo) List(ctx context.Context) ([]model.Todo, error) {
	query := `SELECT id, title, completed, created_at FROM todos ORDER BY id  ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []model.Todo
	for rows.Next() {
		var todo model.Todo
		if err := rows.Scan(&todo.ID, &todo.Title, &todo.Completed, &todo.Created_at); err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *DBInfo) GetTodo(ctx context.Context, id int) (model.Todo, error) {
	query := `SELECT id, title, completed, created_at FROM todos WHERE id = $1`

	var todo model.Todo
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.Created_at,
	)
	if err != nil {
		return model.Todo{}, err
	}

	return todo, nil
}

func (r *DBInfo) CreateTodo(ctx context.Context, m *model.Todo) error {

	query := `INSERT INTO todos (title, completed)VALUES ($1, $2 ) RETURNING id`
	err := r.db.QueryRowContext(ctx, query, m.Title, m.Completed).Scan(&m.ID)
	if err != nil {
		return err
	}

	return nil
}

func (r *DBInfo) UpdateTodo(ctx context.Context, m model.Todo) error {
	query := `UPDATE todos SET title = $1, completed = $2 WHERE id = $3`
	res, err := r.db.ExecContext(ctx, query, m.Title, m.Completed, m.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *DBInfo) DeleteTodo(ctx context.Context, id int) error {
	query := `DELETE FROM todos WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
