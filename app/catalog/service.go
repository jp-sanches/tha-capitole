package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
)

type ProductService interface {
	ListProducts() ([]models.Product, error)
}

type ProductRepository interface {
	ListProducts() ([]models.Product, error)
}

type productService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) ProductService {
	return &productService{
		repo: repo,
	}
}

func (s *productService) ListProducts() ([]models.Product, error) {
	return s.repo.ListProducts()
}
