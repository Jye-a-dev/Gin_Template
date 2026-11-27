package services

import (
	"context"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/your-org/gin_template/internal/common/utils"
	"github.com/your-org/gin_template/internal/modules/example/dto"
	"github.com/your-org/gin_template/internal/modules/example/entities"
)

// ExampleService defines business operations for the example module.
type ExampleService interface {
	List(ctx context.Context) ([]entities.Example, error)
	GetByID(ctx context.Context, id string) (*entities.Example, error)
	Create(ctx context.Context, req dto.CreateExampleRequest) (*entities.Example, error)
	Update(ctx context.Context, id string, req dto.UpdateExampleRequest) (*entities.Example, error)
	Delete(ctx context.Context, id string) error
}

type exampleService struct {
	mu     sync.RWMutex
	items  map[string]entities.Example
	nextID int
}

// NewExampleService creates a thread-safe in-memory ExampleService with a sample record.
func NewExampleService() ExampleService {
	now := time.Now().UTC()
	return &exampleService{
		items: map[string]entities.Example{
			"1": {
				ID:          "1",
				Title:       "Sample Example",
				Description: "Initial seed item for testing CRUD endpoints",
				Completed:   false,
				CreatedAt:   now,
				UpdatedAt:   now,
			},
		},
		nextID: 2,
	}
}

func (s *exampleService) List(ctx context.Context) ([]entities.Example, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]entities.Example, 0, len(s.items))
	for _, item := range s.items {
		result = append(result, item)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.Before(result[j].CreatedAt)
	})

	return result, nil
}

func (s *exampleService) GetByID(ctx context.Context, id string) (*entities.Example, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.items[id]
	if !exists {
		return nil, utils.ErrNotFound("Example not found")
	}

	return &item, nil
}

func (s *exampleService) Create(ctx context.Context, req dto.CreateExampleRequest) (*entities.Example, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := strconv.Itoa(s.nextID)
	s.nextID++

	now := time.Now().UTC()
	item := entities.Example{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.items[id] = item

	return &item, nil
}

func (s *exampleService) Update(ctx context.Context, id string, req dto.UpdateExampleRequest) (*entities.Example, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.items[id]
	if !exists {
		return nil, utils.ErrNotFound("Example not found")
	}

	if req.Title != nil {
		item.Title = *req.Title
	}
	if req.Description != nil {
		item.Description = *req.Description
	}
	if req.Completed != nil {
		item.Completed = *req.Completed
	}
	item.UpdatedAt = time.Now().UTC()

	s.items[id] = item
	return &item, nil
}

func (s *exampleService) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; !exists {
		return utils.ErrNotFound("Example not found")
	}

	delete(s.items, id)
	return nil
}
