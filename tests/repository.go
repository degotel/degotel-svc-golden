package tests

import (
	"vectorako-svc-golden/domain/models"
	"vectorako-svc-golden/domain/types"
)

type MockSpyRepository struct {
	createCalled bool
	updateCalled bool
	deleteCalled bool
}

func NewMockSpyRepository() MockSpyRepository {
	return MockSpyRepository{
		createCalled: false,
		updateCalled: false,
		deleteCalled: false,
	}
}

func (r *MockSpyRepository) Create(model models.Faq) error {
	r.createCalled = true

	return nil
}

func (r *MockSpyRepository) Update(model models.Faq) error {
	r.updateCalled = true

	return nil
}

func (r *MockSpyRepository) Delete(id types.Id) error {
	r.deleteCalled = true

	return nil
}

func (r *MockSpyRepository) Get(id types.Id) (models.Faq, error) {
	return models.Faq{}, nil
}

func (r *MockSpyRepository) List() ([]models.Faq, error) {
	return nil, nil
}

func (r *MockSpyRepository) DeleteHaveBeenCalled() bool {
	result := r.deleteCalled

	r.deleteCalled = false

	return result
}

func (r *MockSpyRepository) CreateHaveBeenCalled() bool {
	result := r.createCalled

	r.createCalled = false

	return result
}

func (r *MockSpyRepository) UpdateHaveBeenCalled() bool {
	result := r.updateCalled

	r.updateCalled = false

	return result
}
