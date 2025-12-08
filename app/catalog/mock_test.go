package catalog

import (
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

type MockProductService struct {
	ListProductsFunc     func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error)
	GetProductByCodeFunc func(code string) (*models.Product, error)
}

func (m *MockProductService) ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc(offset, limit, category, priceLessThan)
	}
	return []models.Product{}, 0, nil
}

func (m *MockProductService) GetProductByCode(code string) (*models.Product, error) {
	if m.GetProductByCodeFunc != nil {
		return m.GetProductByCodeFunc(code)
	}
	return nil, nil
}

type MockProductRepository struct {
	ListProductsFunc     func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error)
	CountProductsFunc    func(category string, priceLessThan *decimal.Decimal) (int64, error)
	GetProductByCodeFunc func(code string) (*models.Product, error)
}

func (m *MockProductRepository) ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
	if m.ListProductsFunc != nil {
		return m.ListProductsFunc(offset, limit, category, priceLessThan)
	}
	return []models.Product{}, nil
}

func (m *MockProductRepository) CountProducts(category string, priceLessThan *decimal.Decimal) (int64, error) {
	if m.CountProductsFunc != nil {
		return m.CountProductsFunc(category, priceLessThan)
	}
	return 0, nil
}

func (m *MockProductRepository) GetProductByCode(code string) (*models.Product, error) {
	if m.GetProductByCodeFunc != nil {
		return m.GetProductByCodeFunc(code)
	}
	return nil, nil
}
