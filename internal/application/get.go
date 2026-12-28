package application

import (
	"vectorako-svc-golden/internal/domain/contracts"
	"vectorako-svc-golden/internal/domain/models"
	"vectorako-svc-golden/internal/domain/types"
)

type GetService struct {
	repository contracts.Persistence
}

func NewGetService(repository contracts.Persistence) GetService {
	return GetService{
		repository: repository,
	}
}

func (s GetService) Do(id string) (models.Faq, error) {
	validId, err := types.NewIdFromString(id)
	if err != nil {
		return models.Faq{}, err
	}

	return s.repository.Get(validId)
}
