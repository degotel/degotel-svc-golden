package tests

import (
	"vectorako-svc-golden/domain/models"
	"vectorako-svc-golden/domain/types"
)

type MockSpyRepository struct {
	createdCalled bool
}

func NewMockSpyRepository() MockSpyRepository {
	return MockSpyRepository{}
}

func (r *MockSpyRepository) Create(model models.Faq) error {
	r.createdCalled = true

	return nil
}

func (r *MockSpyRepository) Update(model models.Faq) error {
	return nil
}

func (r *MockSpyRepository) Delete(id types.Id) error {
	return nil
}

func (r *MockSpyRepository) Get(id types.Id) (models.Faq, error) {
	return models.Faq{}, nil
}

func (r *MockSpyRepository) List() ([]models.Faq, error) {
	return nil, nil
}

func (r *MockSpyRepository) CreateHaveBeenCalled() bool {
	result := r.createdCalled

	r.createdCalled = false

	return result
}
