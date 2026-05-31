package example

// Repository defines the persistence contract for Example records.
// Example:
//
//	repo := storage.NewInMemoryRepository()
//	svc := example.NewService(repo)
type Repository interface {
	Save(e Example) error
	FindByID(id string) (Example, error)
}
