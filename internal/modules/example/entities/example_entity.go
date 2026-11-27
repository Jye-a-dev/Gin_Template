package entities

import "time"

// Example represents the internal domain entity for an example resource.
type Example struct {
	ID          string
	Title       string
	Description string
	Completed   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
