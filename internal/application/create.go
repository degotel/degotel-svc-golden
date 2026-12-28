package application

import (
	"errors"
	"strings"
	"time"
	"vectorako-svc-golden/internal/domain/contracts"
	"vectorako-svc-golden/internal/domain/models"
)

type CreateService struct {
	repository contracts.Persistence
}

func NewCreateService(repository contracts.Persistence) CreateService {
	return CreateService{
		repository: repository,
	}
}

func (s CreateService) Do(id, slug, description, tags string) error {
	model, errs := models.NewFaq(id, slug, description, tags, time.Now(), time.Now())
	if len(errs) > 0 {
		var errStrings []string
		for _, err := range errs {
			errStrings = append(errStrings, err.Error())
		}
		return errors.New(strings.Join(errStrings, ","))
	}

	err := s.repository.Create(model)
	if err != nil {
		return err
	}

	return nil
}
