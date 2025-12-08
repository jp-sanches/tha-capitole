package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
)

type ProductService interface {
	ListProducts(offset, limit int) ([]models.Product, int64, error)
}

type ProductRepository interface {
	ListProducts(offset, limit int) ([]models.Product, error)
	CountProducts() (int64, error)
}
type productService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) ProductService {
	return &productService{
		repo: repo,
	}
}

func (s *productService) ListProducts(offset, limit int) ([]models.Product, int64, error) {
	products, err := s.repo.ListProducts(offset, limit)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountProducts()
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
