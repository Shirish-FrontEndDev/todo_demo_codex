package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"todoapp/backend/internal/domain"
	"todoapp/backend/internal/repository"
)

type TodoService interface {
	ListTodos(ctx context.Context) ([]domain.Todo, error)
	GetTodo(ctx context.Context, id int64) (*domain.Todo, error)
	CreateTodo(ctx context.Context, input domain.CreateTodoInput) (*domain.Todo, error)
	UpdateTodo(ctx context.Context, id int64, input domain.UpdateTodoInput) (*domain.Todo, error)
	DeleteTodo(ctx context.Context, id int64) error
	Ready(ctx context.Context) error
}

type todoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{repo: repo}
}

func (s *todoService) ListTodos(ctx context.Context) ([]domain.Todo, error) {
	return s.repo.List(ctx)
}

func (s *todoService) GetTodo(ctx context.Context, id int64) (*domain.Todo, error) {
	if id <= 0 {
		return nil, errors.New("id must be positive")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *todoService) CreateTodo(ctx context.Context, input domain.CreateTodoInput) (*domain.Todo, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if len(input.Title) > 120 {
		return nil, errors.New("title must be <= 120 chars")
	}
	if len(input.Description) > 500 {
		return nil, errors.New("description must be <= 500 chars")
	}

	created, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("create todo: %w", err)
	}
	return created, nil
}

func (s *todoService) UpdateTodo(ctx context.Context, id int64, input domain.UpdateTodoInput) (*domain.Todo, error) {
	if id <= 0 {
		return nil, errors.New("id must be positive")
	}

	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if len(input.Title) > 120 {
		return nil, errors.New("title must be <= 120 chars")
	}
	if len(input.Description) > 500 {
		return nil, errors.New("description must be <= 500 chars")
	}

	updated, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("update todo: %w", err)
	}
	return updated, nil
}

func (s *todoService) DeleteTodo(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("id must be positive")
	}
	return s.repo.Delete(ctx, id)
}

func (s *todoService) Ready(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
