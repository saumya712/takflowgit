package task

import (
	"errors"
	"time"

	"github.com/saumya712/taskflow/internal/domain"
)

// Service contains business logic related to tasks.
// It does NOT know about HTTP, DB, or frameworks.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// CreateTask creates a new task under a project.
// Business rules:
// - Project must be active
// - Task starts in TODO state
// - Creator becomes initial assignee
func (s *Service) CreateTask(
	project domain.Project,
	creator domain.User,
	title string,
	description string,
	dueDate *time.Time,
) (*domain.Task, error) {

	// Rule: cannot create tasks in archived projects
	if project.Status != domain.ProjectActive {
		return nil, errors.New("cannot create task in archived project")
	}

	task := &domain.Task{
		ProjectID:   project.ID,
		AssigneeID: creator.ID,
		Title:      title,
		Description: description,
		Status:     domain.TaskTodo,
		DueDate:    dueDate,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.repo.Create(task); err != nil {
	return nil, err
}

return task, nil
}

// ChangeTaskStatus updates the status of a task.
// Business rules:
// - Only the assignee can change the status
// - Status transitions must be valid
func (s *Service) ChangeTaskStatus(
	taskID string,
	actor domain.User,
	newStatus domain.TaskStatus,
) error {

	// 1. Fetch task from DB
	task, err := s.repo.GetByID(taskID)
	if err != nil {
		return errors.New("task not found")
	}

	// 2. Rule: only assignee can change status
	if task.AssigneeID != actor.ID {
		return errors.New("only assignee can change task status")
	}

	// 3. Rule: validate state transition
	if !isValidStatusTransition(task.Status, newStatus) {
		return errors.New("invalid task status transition")
	}

	// 4. Apply update
	task.Status = newStatus
	task.UpdatedAt = time.Now()

	// 5. Persist to DB
	return s.repo.Update(task)
}


// isValidStatusTransition enforces allowed task lifecycle changes
func isValidStatusTransition(
	current domain.TaskStatus,
	next domain.TaskStatus,
) bool {

	switch current {
	case domain.TaskTodo:
		return next == domain.TaskInProgress

	case domain.TaskInProgress:
		return next == domain.TaskDone

	case domain.TaskDone:
		return false
	}

	return false
}
func (s *Service) ListTasksForUser(userID string) ([]domain.Task, error) {
	return s.repo.ListByAssignee(userID)
}