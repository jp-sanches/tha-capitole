package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
)

func TestCatalogHandler_GetProducts_Success(t *testing.T) {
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

	mockService := &MockProductService{
		ListProductsFunc: func() ([]models.Product, error) {
			return mockProducts, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var products []models.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}
}

func TestCatalogHandler_GetProducts_ServiceError(t *testing.T) {
	mockService := &MockProductService{
		ListProductsFunc: func() ([]models.Product, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "Failed to fetch products" {
		t.Errorf("expected error message 'Failed to fetch products', got %s", response["error"])
	}
}

func TestCatalogHandler_GetProducts_EmptyList(t *testing.T) {
	mockService := &MockProductService{
		ListProductsFunc: func() ([]models.Product, error) {
			return []models.Product{}, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var products []models.Product
	if err := json.NewDecoder(w.Body).Decode(&products); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(products) != 0 {
		t.Errorf("expected 0 products, got %d", len(products))
	}
}
