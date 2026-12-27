package models

import (
	"time"
	"vectorako-svc-golden/domain/types"
)

type Faq struct {
	Id          string
	Slug        string
	Description string
	Tags        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewFaq(id, slug, description, tags string, createdAt, updatedAt time.Time) (Faq, []error) {
	var errs []error = []error{}

	validId, err := types.NewIdFromString(id)
	if err != nil {
		errs = append(errs, err)
	}

	validSlug, err := types.NewSlug(slug)
	if err != nil {
		errs = append(errs, err)
	}

	validDescription, err := types.NewDescription(description)
	if err != nil {
		errs = append(errs, err)
	}

	return Faq{
		Id:          validId.Value(),
		Slug:        validSlug.Value(),
		Description: validDescription.Value(),
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}, nil
}
