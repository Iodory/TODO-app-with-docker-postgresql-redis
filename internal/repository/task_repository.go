package repository

import "TODO/internal/domain"

type TaskRepository interface {
	Create(task *domain.Task) error
	GetAll() ([]domain.Task, error)
	GetByID(id int) (*domain.Task, error)
	Update(task *domain.Task) error
	Delete(id int) error
}
