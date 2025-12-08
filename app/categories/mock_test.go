package categories

import "github.com/mytheresa/go-hiring-challenge/models"

type MockCategoryService struct {
	ListCategoriesFunc func() ([]models.Category, error)
}

func (m *MockCategoryService) ListCategories() ([]models.Category, error) {
	if m.ListCategoriesFunc != nil {
		return m.ListCategoriesFunc()
	}
	return []models.Category{}, nil
}

type MockCategoriesRepository struct {
	ListCategoriesFunc func() ([]models.Category, error)
}

func (m *MockCategoriesRepository) ListCategories() ([]models.Category, error) {
	if m.ListCategoriesFunc != nil {
		return m.ListCategoriesFunc()
	}
	return []models.Category{}, nil
}
