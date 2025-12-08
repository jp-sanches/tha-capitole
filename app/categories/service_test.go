package categories

import (
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
)

func TestCategoryService_ListCategories_Success(t *testing.T) {
	mockCategories := []models.Category{
		{ID: 1, Code: "boots", Name: "Boots"},
		{ID: 2, Code: "sandals", Name: "Sandals"},
	}

	mockRepo := &MockCategoriesRepository{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return mockCategories, nil
		},
	}

	service := NewCategoryService(mockRepo)

	categories, err := service.ListCategories()

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(categories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(categories))
	}

	if categories[0].Code != "boots" {
		t.Errorf("expected first category code 'boots', got %s", categories[0].Code)
	}
}

func TestCategoryService_ListCategories_RepositoryError(t *testing.T) {
	mockRepo := &MockCategoriesRepository{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return nil, errors.New("database connection failed")
		},
	}

	service := NewCategoryService(mockRepo)

	categories, err := service.ListCategories()

	if err == nil {
		t.Error("expected error, got nil")
	}

	if categories != nil {
		t.Errorf("expected nil categories, got %v", categories)
	}

	if err.Error() != "database connection failed" {
		t.Errorf("expected error 'database connection failed', got %s", err.Error())
	}
}

func TestCategoryService_ListCategories_Empty(t *testing.T) {
	mockRepo := &MockCategoriesRepository{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return []models.Category{}, nil
		},
	}

	service := NewCategoryService(mockRepo)

	categories, err := service.ListCategories()

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(categories) != 0 {
		t.Errorf("expected 0 categories, got %d", len(categories))
	}
}
