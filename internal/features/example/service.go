package example

import "fmt"

// Service implements the example feature business rules.
type Service struct {
	repo Repository
}

// NewService creates a Service with the given Repository.
// Example:
//
//	svc := example.NewService(repo)
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create validates and persists a new Example.
// Example:
//
//	err := svc.Create("abc-123", "hello world")
func (s *Service) Create(id, name string) error {
	if id == "" {
		return fmt.Errorf("id must not be empty")
	}
	return s.repo.Save(Example{ID: id, Name: name})
}
