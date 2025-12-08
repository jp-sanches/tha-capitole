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
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			return mockProducts, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			return 2, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total,

		err := service.ListProducts(0, 10, "", nil)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	if total != 2 {
		t.Errorf("expected total 2, got %d", total)
	}

	if products[0].Code != "PROD001" {
		t.Errorf("expected first product code PROD001, got %s", products[0].Code)
	}
}

func TestProductService_GetAllProducts_RepositoryError(t *testing.T) {
	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			return nil, errors.New("database connection failed")
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			return 0, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(0, 10, "", nil)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if products != nil {
		t.Errorf("expected nil products, got %v", products)
	}

	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}

	if err.Error() != "database connection failed" {
		t.Errorf("expected error 'database connection failed', got %s", err.Error())
	}
}

func TestProductService_GetAllProducts_EmptyList(t *testing.T) {
	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			return []models.Product{}, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			return 0, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(0, 10, "", nil)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 0 {
		t.Errorf("expected 0 products, got %d", len(products))
	}

	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}
}

func TestProductService_ListProducts_WithPagination(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    3,
			Code:  "PROD003",
			Price: decimal.NewFromFloat(150.00),
		},
	}

	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			if offset != 5 || limit != 3 {
				t.Errorf("expected offset=5 and limit=3, got offset=%d and limit=%d", offset, limit)
			}
			return mockProducts, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			return 20, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(5, 3, "", nil)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	if total != 20 {
		t.Errorf("expected total 20, got %d", total)
	}
}

func TestProductService_ListProducts_CountError(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(100.00),
		},
	}

	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			return mockProducts, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			return 0, errors.New("count query failed")
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(0, 10, "", nil)

	if err == nil {
		t.Error("expected error, got nil")
	}

	if products != nil {
		t.Errorf("expected nil products, got %v", products)
	}

	if total != 0 {
		t.Errorf("expected total 0, got %d", total)
	}

	if err.Error() != "count query failed" {
		t.Errorf("expected error 'count query failed', got %s", err.Error())
	}
}

func TestProductService_ListProducts_WithCategoryFilter(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(100.00),
		},
	}

	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			if category != "CLOTHING" {
				t.Errorf("expected category filter 'CLOTHING', got '%s'", category)
			}
			return mockProducts, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			if category != "CLOTHING" {
				t.Errorf("expected category filter 'CLOTHING', got '%s'", category)
			}
			return 1, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(0, 10, "CLOTHING", nil)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
}

func TestProductService_ListProducts_WithPriceFilter(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(50.00),
		},
	}

	testLimit := decimal.NewFromFloat(100.00)

	mockRepo := &MockProductRepository{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
			if priceLessThan == nil || !priceLessThan.Equal(testLimit) {
				t.Errorf("expected price filter 100.00, got %v", priceLessThan)
			}
			return mockProducts, nil
		},
		CountProductsFunc: func(category string, priceLessThan *decimal.Decimal) (int64, error) {
			if priceLessThan == nil || !priceLessThan.Equal(testLimit) {
				t.Errorf("expected price filter 100.00, got %v", priceLessThan)
			}
			return 1, nil
		},
	}

	service := NewProductService(mockRepo)

	products, total, err := service.ListProducts(0, 10, "", &testLimit)

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
}
