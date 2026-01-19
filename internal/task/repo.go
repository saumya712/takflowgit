package task

import "github.com/saumya712/taskflow/internal/domain"

type Repository interface {
	Create(task *domain.Task) error
	GetByID(id string) (*domain.Task, error)
	Update(task *domain.Task) error
	ListByAssignee(userID string) ([]domain.Task, error)
}
