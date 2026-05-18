package postgres

import (
	"TODO/internal/domain"
	"context"

	"github.com/jackc/pgx/v4"
)

type TaskPostgresRepo struct {
	conn *pgx.Conn
}

func NewTaskPostgresRepo(conn *pgx.Conn) *TaskPostgresRepo {
	return &TaskPostgresRepo{conn: conn}
}

func (r *TaskPostgresRepo) Create(task *domain.Task) error {
	query := `INSERT INTO tasks (title, description, completed, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	err := r.conn.QueryRow(context.Background(), query,
		task.Title,
		task.Description,
		task.Completed,
		task.CreatedAt,
	).Scan(&task.Id)

	return err
}

func (r *TaskPostgresRepo) GetByID(id int) (*domain.Task, error) {
	query := `
		SELECT * 
		FROM tasks
		WHERE id = $1
	`

	var task domain.Task
	err := r.conn.QueryRow(context.Background(), query, id).Scan(
		&task.Id,
		&task.Title,
		&task.Description,
		&task.Completed,
		&task.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *TaskPostgresRepo) GetAll() ([]domain.Task, error) {
	query := `SELECT *
		FROM tasks	
		ORDER BY id ASC
	`

	rows, err := r.conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []domain.Task

	for rows.Next() {
		var task domain.Task

		err := rows.Scan(
			&task.Id,
			&task.Title,
			&task.Description,
			&task.Completed,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *TaskPostgresRepo) Update(task *domain.Task) error {
	query := `
		UPDATE tasks
		SET title = $2, description = $3, completed = $4, created_at = $5
		WHERE id = $1 
	`

	_, err := r.conn.Exec(context.Background(), query,
		task.Id,
		task.Title,
		task.Description,
		task.Completed,
		task.CreatedAt,
	)

	return err
}

func (r *TaskPostgresRepo) Delete(id int) error {
	query := `
		DELETE FROM tasks
		WHERE id = $1
	`

	_, err := r.conn.Exec(context.Background(), query, id)

	return err
}
