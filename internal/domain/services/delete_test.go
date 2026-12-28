package services_test

import (
	"testing"
	"vectorako-svc-golden/internal/domain/services"
	"vectorako-svc-golden/internal/domain/types"
	"vectorako-svc-golden/internal/tests"

	"github.com/stretchr/testify/assert"
)

func TestDelete_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewDeleteService(&repository)
	err := sut.Do(tests.ValidId)

	assert.Nil(t, err)
	assert.True(t, repository.DeleteHaveBeenCalled())
}

func TestDelete_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewDeleteService(&repository)
	err := sut.Do(tests.NotValidId)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, repository.DeleteHaveBeenCalled())
}
