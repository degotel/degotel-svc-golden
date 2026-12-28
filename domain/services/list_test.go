package services_test

import (
	"testing"
	"vectorako-svc-golden/domain/models"
	"vectorako-svc-golden/domain/services"
	"vectorako-svc-golden/tests"

	"github.com/stretchr/testify/assert"
)

func TestList_ItShouldCreateAResources(t *testing.T) {
	repository := tests.NewMockSpyRepository()

	sut := services.NewListService(&repository)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Faq{}, model)
	assert.True(t, repository.ListHaveBeenCalled())
}
