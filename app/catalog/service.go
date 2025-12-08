package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type ProductService interface {
	ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error)
}

type ProductRepository interface {
	ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error)
	CountProducts(category string, priceLessThan *decimal.Decimal) (int64, error)
}

type productService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) ProductService {
	return &productService{
		repo: repo,
	}
}

func (s *productService) ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
	products, err := s.repo.ListProducts(offset, limit, category, priceLessThan)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountProducts(category, priceLessThan)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}
