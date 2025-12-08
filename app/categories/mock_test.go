package categories

import "github.com/mytheresa/go-hiring-challenge/models"

type MockCategoryService struct {
	ListCategoriesFunc func() ([]models.Category, error)
	CreateCategoryFunc func(req *CreateCategoryRequest) (*models.Category, error)
}

func (m *MockCategoryService) ListCategories() ([]models.Category, error) {
	if m.ListCategoriesFunc != nil {
		return m.ListCategoriesFunc()
	}
	return []models.Category{}, nil
}

func (m *MockCategoryService) CreateCategory(req *CreateCategoryRequest) (*models.Category, error) {
	if m.CreateCategoryFunc != nil {
		return m.CreateCategoryFunc(req)
	}
	return nil, nil
}

type MockCategoriesRepository struct {
	ListCategoriesFunc    func() ([]models.Category, error)
	CreateCategoryFunc    func(category *models.Category) error
	GetCategoryByCodeFunc func(code string) (*models.Category, error)
}

func (m *MockCategoriesRepository) ListCategories() ([]models.Category, error) {
	if m.ListCategoriesFunc != nil {
		return m.ListCategoriesFunc()
	}
	return []models.Category{}, nil
}

func (m *MockCategoriesRepository) CreateCategory(category *models.Category) error {
	if m.CreateCategoryFunc != nil {
		return m.CreateCategoryFunc(category)
	}
	return nil
}

func (m *MockCategoriesRepository) GetCategoryByCode(code string) (*models.Category, error) {
	if m.GetCategoryByCodeFunc != nil {
		return m.GetCategoryByCodeFunc(code)
	}
	return nil, nil
}
