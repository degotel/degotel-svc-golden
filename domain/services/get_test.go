package services_test

import (
	"testing"
	"vectorako-svc-golden/domain/models"
	"vectorako-svc-golden/domain/services"
	"vectorako-svc-golden/domain/types"
	"vectorako-svc-golden/tests"

	"github.com/stretchr/testify/assert"
)

func TestGet_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewGetService(&repository)
	model, err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.IsType(t, models.Faq{}, model)
	assert.True(t, repository.GetHaveBeenCalled())
}

func TestGet_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewGetService(&repository)
	model, err := sut.Do(tests.NotValidId)

	assert.Empty(t, model)
	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, repository.GetHaveBeenCalled())
}
