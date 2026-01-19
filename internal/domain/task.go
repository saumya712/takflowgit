package domain

import "time"

// TaskStatus represents the lifecycle of a task
type TaskStatus string

const (
	TaskTodo       TaskStatus = "todo"
	TaskInProgress TaskStatus = "in_progress"
	TaskDone       TaskStatus = "done"
)

// Task represents a unit of work inside a project
type Task struct {
	ID          string
	ProjectID  string
	AssigneeID string

	Title       string
	Description string
	Status      TaskStatus

	DueDate   *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
