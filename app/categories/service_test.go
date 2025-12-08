package categories

import (
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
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

func TestCategoryService_CreateCategory_Success(t *testing.T) {
	mockRepo := &MockCategoriesRepository{
		GetCategoryByCodeFunc: func(code string) (*models.Category, error) {
			return nil, gorm.ErrRecordNotFound
		},
		CreateCategoryFunc: func(category *models.Category) error {
			category.ID = 1
			return nil
		},
	}

	service := NewCategoryService(mockRepo)

	req := &CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}

	category, err := service.CreateCategory(req)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if category.Code != "boots" {
		t.Errorf("expected category code 'boots', got %s", category.Code)
	}

	if category.Name != "Boots" {
		t.Errorf("expected category name 'Boots', got %s", category.Name)
	}
}

func TestCategoryService_CreateCategory_ValidationError_MissingCode(t *testing.T) {
	mockRepo := &MockCategoriesRepository{}
	service := NewCategoryService(mockRepo)

	req := &CreateCategoryRequest{
		Code: "",
		Name: "Boots",
	}

	category, err := service.CreateCategory(req)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if category != nil {
		t.Errorf("expected nil category, got %v", category)
	}

	if !errors.Is(err, ErrCodeRequired) {
		t.Errorf("expected ErrCodeRequired, got %v", err)
	}
}

func TestCategoryService_CreateCategory_ValidationError_MissingName(t *testing.T) {
	mockRepo := &MockCategoriesRepository{}
	service := NewCategoryService(mockRepo)

	req := &CreateCategoryRequest{
		Code: "boots",
		Name: "",
	}

	category, err := service.CreateCategory(req)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if category != nil {
		t.Errorf("expected nil category, got %v", category)
	}

	if !errors.Is(err, ErrNameRequired) {
		t.Errorf("expected ErrNameRequired, got %v", err)
	}
}

func TestCategoryService_CreateCategory_AlreadyExists(t *testing.T) {
	mockRepo := &MockCategoriesRepository{
		GetCategoryByCodeFunc: func(code string) (*models.Category, error) {
			return &models.Category{ID: 1, Code: "boots", Name: "Boots"}, nil
		},
	}

	service := NewCategoryService(mockRepo)

	req := &CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}

	category, err := service.CreateCategory(req)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if category != nil {
		t.Errorf("expected nil category, got %v", category)
	}

	if !errors.Is(err, ErrCategoryExists) {
		t.Errorf("expected ErrCategoryExists, got %v", err)
	}
}

func TestCategoryService_CreateCategory_RepositoryError(t *testing.T) {
	mockRepo := &MockCategoriesRepository{
		GetCategoryByCodeFunc: func(code string) (*models.Category, error) {
			return nil, gorm.ErrRecordNotFound
		},
		CreateCategoryFunc: func(category *models.Category) error {
			return errors.New("database error")
		},
	}

	service := NewCategoryService(mockRepo)

	req := &CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}

	category, err := service.CreateCategory(req)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if category != nil {
		t.Errorf("expected nil category, got %v", category)
	}

	if err.Error() != "database error" {
		t.Errorf("expected error 'database error', got %s", err.Error())
	}
}
