package repository

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"todoapp/backend/internal/domain"
)

var ErrNotFound = errors.New("todo not found")

type TodoRepository interface {
	List(ctx context.Context) ([]domain.Todo, error)
	GetByID(ctx context.Context, id int64) (*domain.Todo, error)
	Create(ctx context.Context, input domain.CreateTodoInput) (*domain.Todo, error)
	Update(ctx context.Context, id int64, input domain.UpdateTodoInput) (*domain.Todo, error)
	Delete(ctx context.Context, id int64) error
	Ping(ctx context.Context) error
}

type inMemoryTodoRepository struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]domain.Todo
}

func NewInMemoryTodoRepository() TodoRepository {
	return &inMemoryTodoRepository{
		nextID: 1,
		items:  make(map[int64]domain.Todo),
	}
}

func (r *inMemoryTodoRepository) List(_ context.Context) ([]domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Todo, 0, len(r.items))
	for _, item := range r.items {
		result = append(result, item)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID > result[j].ID
	})
	return result, nil
}

func (r *inMemoryTodoRepository) GetByID(_ context.Context, id int64) (*domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	copy := item
	return &copy, nil
}

func (r *inMemoryTodoRepository) Create(_ context.Context, input domain.CreateTodoInput) (*domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now().UTC()
	item := domain.Todo{
		ID:          r.nextID,
		Title:       input.Title,
		Description: input.Description,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	r.nextID++
	r.items[item.ID] = item
	copy := item
	return &copy, nil
}

func (r *inMemoryTodoRepository) Update(_ context.Context, id int64, input domain.UpdateTodoInput) (*domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	item, ok := r.items[id]
	if !ok {
		return nil, ErrNotFound
	}

	item.Title = input.Title
	item.Description = input.Description
	item.Completed = input.Completed
	item.UpdatedAt = time.Now().UTC()

	r.items[id] = item
	copy := item
	return &copy, nil
}

func (r *inMemoryTodoRepository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.items[id]; !ok {
		return ErrNotFound
	}
	delete(r.items, id)
	return nil
}

func (r *inMemoryTodoRepository) Ping(_ context.Context) error {
	return nil
}
