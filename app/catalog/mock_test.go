package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
)

type MockProductService struct {
	ListProductsFunc func(offset, limit int) ([]models.Product, int64, error)
}

func (m *MockProductService) ListProducts(offset, limit int) ([]models.Product, int64, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc(offset, limit)
	}
	return []models.Product{}, 0, nil
}

type MockProductRepository struct {
	ListProductsFunc  func(offset, limit int) ([]models.Product, error)
	CountProductsFunc func() (int64, error)
}

func (m *MockProductRepository) ListProducts(offset, limit int) ([]models.Product, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc(offset, limit)
	}
	return []models.Product{}, nil
}

func (m *MockProductRepository) CountProducts() (int64, error) {
	if m.CountProductsFunc != nil {
		return m.CountProductsFunc()
	}
	return 0, nil
}
