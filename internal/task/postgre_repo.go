package task

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/saumya712/taskflow/internal/domain"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(task *domain.Task) error {
	task.ID = uuid.New().String()
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()

	query := `
		INSERT INTO tasks (
			id, project_id, assignee_id, title, description,
			status, due_date, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`

	_, err := r.db.ExecContext(
		context.Background(),
		query,
		task.ID,
		task.ProjectID,
		task.AssigneeID,
		task.Title,
		task.Description,
		task.Status,
		task.DueDate,
		task.CreatedAt,
		task.UpdatedAt,
	)

	return err
}

func (r *PostgresRepository) GetByID(id string) (*domain.Task, error) {

	query := `
		SELECT id, project_id, assignee_id, title, description,
		       status, due_date, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	var task domain.Task

	err := r.db.QueryRow(query, id).Scan(
		&task.ID,
		&task.ProjectID,
		&task.AssigneeID,
		&task.Title,
		&task.Description,
		&task.Status,
		&task.DueDate,
		&task.CreatedAt,
		&task.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &task, nil
}


func (r *PostgresRepository) Update(task *domain.Task) error {

	query := `
		UPDATE tasks
		SET status = $1,
		    updated_at = $2
		WHERE id = $3
	`

	_, err := r.db.Exec(
		query,
		task.Status,
		task.UpdatedAt,
		task.ID,
	)

	return err
}

func (r *PostgresRepository) ListByAssignee(userID string) ([]domain.Task, error) {

	query := `
		SELECT id, project_id, assignee_id, title, description,
		       status, due_date, created_at, updated_at
		FROM tasks
		WHERE assignee_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)

	for rows.Next() {
		var task domain.Task

		err := rows.Scan(
			&task.ID,
			&task.ProjectID,
			&task.AssigneeID,
			&task.Title,
			&task.Description,
			&task.Status,
			&task.DueDate,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}
