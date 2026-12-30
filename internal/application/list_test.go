package application_test

import (
	"testing"
	"degotel-svc-golden/internal/application"
	"degotel-svc-golden/internal/domain/models"
	"degotel-svc-golden/internal/tests"

	"github.com/stretchr/testify/assert"
)

var listRepository = tests.NewMockSpyRepository()
var listLogger = tests.NewStubLogger()

func TestList_ItShouldCreateAResources(t *testing.T) {
	sut := application.NewListService(&listRepository, listLogger)
	model, err := sut.Do()

	assert.Nil(t, err)
	assert.IsType(t, []models.Faq{}, model)
	assert.True(t, listRepository.ListHaveBeenCalled())
}
