package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
)

type MockProductService struct {
	ListProductsFunc func() ([]models.Product, error)
}

func (m *MockProductService) ListProducts() ([]models.Product, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc()
	}
	return []models.Product{}, nil
}

type MockProductRepository struct {
	ListProductsFunc func() ([]models.Product, error)
}

func (m *MockProductRepository) ListProducts() ([]models.Product, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc()
	}
	return []models.Product{}, nil
}
