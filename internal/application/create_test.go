package application_test

import (
	"testing"
	"vectorako-svc-golden/internal/application"
	"vectorako-svc-golden/internal/domain/types"
	"vectorako-svc-golden/internal/tests"

	"github.com/stretchr/testify/assert"
)

func TestCreate_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, repository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidId(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.NotValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidId.Error())
	assert.False(t, repository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidSlug(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.NotValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidSlug.Error())
	assert.False(t, repository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidDescription(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.ValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, repository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidTags(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.False(t, repository.CreateHaveBeenCalled())
}

func TestCreate_ItShouldResultAnErrorOnInvalidValues(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := application.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.NotValidDescription, tests.NotValidTags)

	assert.ErrorContains(t, err, types.ErrInvalidTags.Error())
	assert.ErrorContains(t, err, types.ErrInvalidDescription.Error())
	assert.False(t, repository.CreateHaveBeenCalled())
}
