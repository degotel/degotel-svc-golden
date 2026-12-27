package services_test

import (
	"testing"
	"vectorako-svc-golden/domain/services"
	"vectorako-svc-golden/tests"

	"github.com/stretchr/testify/assert"
)

func TestCreate_ItShouldCreateAResourceOnValidValues(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewCreateService(&repository)
	err := sut.Do(tests.ValidId, tests.ValidSlug, tests.ValidDescription, tests.ValidTags)

	assert.Nil(t, err)
	assert.True(t, repository.CreateHaveBeenCalled())
}
