package service

import (
	"TODO/internal/domain"
	"TODO/internal/repository"
	"errors"
	"time"
)

type TaskService interface {
	Create(task *domain.Task) error
	GetAll() ([]domain.Task, error)
	GetByID(id int) (*domain.Task, error)
	Update(task *domain.Task) error
	Delete(id int) error
}

type TaskServiceImpl struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskServiceImpl {
	return &TaskServiceImpl{repo: repo}
}

func (s *TaskServiceImpl) Create(task *domain.Task) error {
	if task.Title == "" {
		return errors.New("empty title")
	}

	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}

	return s.repo.Create(task)
}

func (s *TaskServiceImpl) GetAll() ([]domain.Task, error) {
	return s.repo.GetAll()
}

func (s *TaskServiceImpl) GetByID(id int) (*domain.Task, error) {
	if id <= 0 {
		return nil, errors.New("invalid id")
	}

	return s.repo.GetByID(id)
}

func (s *TaskServiceImpl) Update(task *domain.Task) error {
	if task.Title == "" {
		return errors.New("empty title")
	}

	if task.Id <= 0 {
		return errors.New("invalid id")
	}

	return s.repo.Update(task)
}

func (s *TaskServiceImpl) Delete(id int) error {
	if id <= 0 {
		return errors.New("invalid id")
	}

	return s.repo.Delete(id)
}
