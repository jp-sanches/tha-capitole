package categories

import (
	"errors"

	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/gorm"
)

type CategoryService interface {
	ListCategories() ([]models.Category, error)
	CreateCategory(req *CreateCategoryRequest) (*models.Category, error)
}

type CategoriesRepository interface {
	ListCategories() ([]models.Category, error)
	CreateCategory(category *models.Category) error
	GetCategoryByCode(code string) (*models.Category, error)
}

type categoryService struct {
	repo CategoriesRepository
}

func NewCategoryService(repo CategoriesRepository) CategoryService {
	return &categoryService{
		repo: repo,
	}
}

func (s *categoryService) ListCategories() ([]models.Category, error) {
	return s.repo.ListCategories()
}

func (s *categoryService) CreateCategory(req *CreateCategoryRequest) (*models.Category, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	existing, err := s.repo.GetCategoryByCode(req.Code)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, ErrCategoryExists
	}

	category := &models.Category{
		Code: req.Code,
		Name: req.Name,
	}

	if err := s.repo.CreateCategory(category); err != nil {
		return nil, err
	}

	return category, nil
}
