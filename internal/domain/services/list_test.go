package services_test

import (
	"testing"
	"vectorako-svc-golden/internal/domain/models"
	"vectorako-svc-golden/internal/domain/services"
	"vectorako-svc-golden/internal/tests"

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
