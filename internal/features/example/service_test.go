package example_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YOUR_ORG/myapp/internal/features/example"
)

func TestService_Create_PersistsExample(t *testing.T) {
	t.Parallel()

	// Arrange
	repo := &fakeRepository{}
	svc := example.NewService(repo)

	// Act
	err := svc.Create("abc-123", "hello world")

	// Assert
	require.NoError(t, err)
	assert.Len(t, repo.saved, 1)
	assert.Equal(t, "abc-123", repo.saved[0].ID)
}

func TestService_Create_ReturnsErrorWhenIDIsEmpty(t *testing.T) {
	t.Parallel()

	// Arrange
	svc := example.NewService(&fakeRepository{})

	// Act
	err := svc.Create("", "hello world")

	// Assert
	require.Error(t, err)
	assert.ErrorContains(t, err, "id must not be empty")
}

// fakeRepository is a simple in-memory stub for testing.
type fakeRepository struct {
	saved []example.Example
	err   error
}

func (r *fakeRepository) Save(e example.Example) error {
	if r.err != nil {
		return r.err
	}
	r.saved = append(r.saved, e)
	return nil
}

func (r *fakeRepository) FindByID(id string) (example.Example, error) {
	for _, e := range r.saved {
		if e.ID == id {
			return e, nil
		}
	}
	return example.Example{}, errors.New("not found")
}
