package categories

import "github.com/mytheresa/go-hiring-challenge/models"

type CategoryService interface {
	ListCategories() ([]models.Category, error)
}

type CategoriesRepository interface {
	ListCategories() ([]models.Category, error)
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
