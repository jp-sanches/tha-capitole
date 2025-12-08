package catalog

import (
	"errors"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

func TestProductService_GetAllProducts_Success(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(100.00),
		},
		{
			ID:    2,
			Code:  "PROD002",
			Price: decimal.NewFromFloat(200.00),
		},
	}

	mockRepo := &MockProductRepository{
		ListProductsFunc: func() ([]models.Product, error) {
			return mockProducts, nil
		},
	}

	service := NewProductService(mockRepo)

	products, err := service.ListProducts()

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	if products[0].Code != "PROD001" {
		t.Errorf("expected first product code PROD001, got %s", products[0].Code)
	}
}

func TestProductService_GetAllProducts_RepositoryError(t *testing.T) {
	mockRepo := &MockProductRepository{
		ListProductsFunc: func() ([]models.Product, error) {
			return nil, errors.New("database connection failed")
		},
	}

	service := NewProductService(mockRepo)

	products, err := service.ListProducts()

	if err == nil {
		t.Error("expected error, got nil")
	}

	if products != nil {
		t.Errorf("expected nil products, got %v", products)
	}

	if err.Error() != "database connection failed" {
		t.Errorf("expected error 'database connection failed', got %s", err.Error())
	}
}

func TestProductService_GetAllProducts_EmptyList(t *testing.T) {
	mockRepo := &MockProductRepository{
		ListProductsFunc: func() ([]models.Product, error) {
			return []models.Product{}, nil
		},
	}

	service := NewProductService(mockRepo)

	products, err := service.ListProducts()

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 0 {
		t.Errorf("expected 0 products, got %d", len(products))
	}
}
