package application

import (
	"vectorako-svc-golden/internal/domain/contracts"
	"vectorako-svc-golden/internal/domain/models"
)

type ListService struct {
	repository contracts.Persistence
	logger     contracts.Logger
}

func NewListService(repository contracts.Persistence, logger contracts.Logger) ListService {
	return ListService{
		repository: repository,
		logger:     logger,
	}
}

func (s ListService) Do() ([]models.Faq, error) {
	return s.repository.List()
}
