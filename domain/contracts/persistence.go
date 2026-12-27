package contracts

import (
	"vectorako-svc-golden/domain/models"
	"vectorako-svc-golden/domain/types"
)

type Persistence interface {
	Create(model models.Faq) error
	Update(model models.Faq) error
	Delete(id types.Id) error
	Get(id types.Id) (models.Faq, error)
	List() ([]models.Faq, error)
}
