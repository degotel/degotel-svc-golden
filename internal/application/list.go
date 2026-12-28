package application

import (
	"vectorako-svc-golden/internal/domain/contracts"
	"vectorako-svc-golden/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
}

func NewListService(repository contracts.Persistence) ListService {
	return ListService{
		repository: repository,
	}
}

func (s ListService) Do() ([]models.Faq, error) {
	return s.repository.List()
}
