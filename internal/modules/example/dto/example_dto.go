package dto

import (
	"time"

	"github.com/your-org/gin_template/internal/modules/example/entities"
)

// CreateExampleRequest defines the payload for creating an example item.
type CreateExampleRequest struct {
	Title       string `json:"title" binding:"required,min=2,max=120" example:"Learn Go Gin"`
	Description string `json:"description" binding:"omitempty,max=500" example:"Build a production-ready REST API"`
}

// UpdateExampleRequest defines the payload for partially updating an example item.
type UpdateExampleRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=2,max=120" example:"Updated Title"`
	Description *string `json:"description" binding:"omitempty,max=500" example:"Updated description"`
	Completed   *bool   `json:"completed" example:"true"`
}

// ExampleResponse defines the serialized example resource returned to clients.
type ExampleResponse struct {
	ID          string    `json:"id" example:"1"`
	Title       string    `json:"title" example:"Learn Go Gin"`
	Description string    `json:"description" example:"Build a production-ready REST API"`
	Completed   bool      `json:"completed" example:"false"`
	CreatedAt   time.Time `json:"created_at" example:"2026-01-01T00:00:00Z"`
	UpdatedAt   time.Time `json:"updated_at" example:"2026-01-01T00:00:00Z"`
}

// ToExampleResponse maps an Example entity to ExampleResponse DTO.
func ToExampleResponse(e entities.Example) ExampleResponse {
	return ExampleResponse{
		ID:          e.ID,
		Title:       e.Title,
		Description: e.Description,
		Completed:   e.Completed,
		CreatedAt:   e.CreatedAt,
		UpdatedAt:   e.UpdatedAt,
	}
}

// ToExampleResponseList maps a slice of Example entities to ExampleResponse DTOs.
func ToExampleResponseList(items []entities.Example) []ExampleResponse {
	res := make([]ExampleResponse, 0, len(items))
	for _, item := range items {
		res = append(res, ToExampleResponse(item))
	}
	return res
}
