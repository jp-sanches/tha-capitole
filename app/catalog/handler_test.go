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
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			return mockProducts, 2, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {

		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Products) != 2 {
		t.Errorf("expected 2 products, got %d", len(response.Products))
	}

	if response.Total != 2 {
		t.Errorf("expected total 2, got %d", response.Total)
	}

	if response.Offset != 0 {
		t.Errorf("expected offset 0, got %d", response.Offset)
	}

	if response.Limit != 10 {
		t.Errorf("expected limit 10, got %d", response.Limit)
	}
}

func TestCatalogHandler_GetProducts_ServiceError(t *testing.T) {
	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			return nil, 0, errors.New("database error")
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.
		NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "database error" {
		t.Errorf("expected error message 'database error', got %s", response["error"])
	}
}

func TestCatalogHandler_GetProducts_EmptyList(t *testing.T) {
	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			return []models.Product{}, 0, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Products) != 0 {
		t.Errorf("expected 0 products, got %d", len(response.Products))
	}

	if response.Total != 0 {
		t.Errorf("expected total 0, got %d", response.Total)
	}
}

func TestCatalogHandler_GetProducts_WithPagination(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    3,
			Code:  "PROD003",
			Price: decimal.NewFromFloat(150.00),
		},
	}

	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			if offset != 2 || limit != 5 {
				t.Errorf("expected offset=2 and limit=5, got offset=%d and limit=%d", offset, limit)
			}
			return mockProducts, 10, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog?offset=2&limit=5", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Offset != 2 {
		t.Errorf("expected offset 2, got %d", response.Offset)
	}

	if response.Limit != 5 {
		t.Errorf("expected limit 5, got %d", response.Limit)
	}

	if response.Total != 10 {
		t.Errorf("expected total 10, got %d", response.Total)
	}
}

func TestCatalogHandler_GetProducts_InvalidLimit(t *testing.T) {
	tests := []struct {
		name          string
		queryLimit    string
		expectedError string
	}{
		{"limit negative", "-1", "limit must be greater than or equal to 1"},
		{"limit zero", "0", "limit must be greater than or equal to 1"},
		{"limit too high", "101", "limit must be less than or equal to 100"},
		{"limit non-integer", "abc", "limit must be a valid integer"},
		{"limit float", "10.5", "limit must be a valid integer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockProductService{
				ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
					t.Error("service should not be called with invalid limit")
					return []models.Product{}, 0, nil
				},
			}

			handler := NewCatalogHandler(mockService)

			req := httptest.NewRequest(http.MethodGet, "/catalog?limit="+tt.queryLimit, nil)
			w := httptest.NewRecorder()

			handler.ListProducts(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}

			var response map[string]string
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response["error"] != tt.expectedError {
				t.Errorf("expected error '%s', got '%s'", tt.expectedError, response["error"])
			}
		})

	}
}

func TestCatalogHandler_GetProducts_InvalidOffset(t *testing.T) {
	tests := []struct {
		name          string
		queryOffset   string
		expectedError string
	}{
		{"offset negative", "-1", "offset must be greater than or equal to 0"},
		{"offset non-integer", "abc", "offset must be a valid integer"},
		{"offset float", "5.5", "offset must be a valid integer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockProductService{
				ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
					t.Error("service should not be called with invalid offset")
					return []models.Product{}, 0, nil
				},
			}

			handler := NewCatalogHandler(mockService)

			req := httptest.NewRequest(http.MethodGet, "/catalog?offset="+tt.queryOffset, nil)
			w := httptest.NewRecorder()

			handler.ListProducts(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.
					StatusBadRequest, w.Code)
			}

			var response map[string]string
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response["error"] != tt.expectedError {
				t.Errorf("expected error '%s', got '%s'", tt.expectedError, response["error"])
			}
		})
	}
}

func TestCatalogHandler_GetProducts_DefaultPagination(t *testing.T) {
	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			if offset != 0 {
				t.Errorf("expected default offset 0, got %d", offset)
			}
			if limit != 10 {
				t.Errorf("expected default limit 10, got %d", limit)
			}
			return []models.Product{}, 0, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCatalogHandler_GetProducts_ValidEdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		offset        string
		limit         string
		expectedLimit int
	}{
		{"limit minimum", "0", "1", 1},
		{"limit maximum", "0", "100", 100},
		{"offset large", "1000", "10", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockProductService{
				ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
					if limit != tt.expectedLimit {
						t.Errorf("expected limit %d, got %d", tt.expectedLimit, limit)
					}
					return []models.Product{}, 0, nil
				},
			}

			handler := NewCatalogHandler(mockService)

			url := "/catalog?offset=" + tt.offset + "&limit=" + tt.limit
			req := httptest.NewRequest(http.MethodGet, url, nil)
			w := httptest.NewRecorder()

			handler.ListProducts(w, req)

			if w.Code != http.StatusOK {
				t.
					Errorf("expected status %d, got %d", http.StatusOK, w.Code)
			}
		})
	}
}

func TestCatalogHandler_GetProducts_WithCategoryFilter(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(100.00),
			Category: models.Category{
				Code: "CLOTHING",
				Name: "Clothing",
			},
		},
	}

	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			if category != "CLOTHING" {
				t.Errorf("expected category filter 'CLOTHING', got '%s'", category)
			}
			return mockProducts, 1, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Products) != 1 {
		t.Errorf("expected 1 product, got %d", len(response.Products))
	}

	if response.Total != 1 {
		t.Errorf("expected total 1, got %d", response.Total)
	}
}

func TestCatalogHandler_GetProducts_WithPriceLessThanFilter(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(50.00),
		},
	}

	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			if priceLessThan == nil {
				t.Error("expected price filter to be set")
			} else if !priceLessThan.Equal(decimal.NewFromFloat(100.00)) {
				t.Errorf("expected price filter 100.00, got %v", priceLessThan)
			}
			return mockProducts, 1, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog?price_less_than=100.00", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Products) != 1 {
		t.Errorf("expected 1 product, got %d", len(response.Products))
	}

	if response.Total != 1 {
		t.Errorf("expected total 1, got %d", response.Total)
	}
}

func TestCatalogHandler_GetProducts_WithMultipleFilters(t *testing.T) {
	mockProducts := []models.Product{
		{
			ID:    1,
			Code:  "PROD001",
			Price: decimal.NewFromFloat(50.00),
			Category: models.Category{
				Code: "CLOTHING",
				Name: "Clothing",
			},
		},
	}

	mockService := &MockProductService{
		ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
			if category != "CLOTHING" {
				t.Errorf("expected category filter 'CLOTHING', got '%s'", category)
			}
			if priceLessThan == nil || !priceLessThan.Equal(decimal.NewFromFloat(100.00)) {
				t.Errorf("expected price filter 100.00, got %v", priceLessThan)
			}
			return mockProducts, 1, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog?category=CLOTHING&price_less_than=100.00", nil)
	w := httptest.NewRecorder()

	handler.ListProducts(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListProductsResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Products) != 1 {
		t.Errorf("expected 1 product, got %d", len(response.Products))
	}
}

func TestCatalogHandler_GetProducts_InvalidPriceFilter(t *testing.T) {
	tests := []struct {
		name          string
		priceValue    string
		expectedError string
	}{
		{"price non-numeric", "abc", "price_less_than must be a valid decimal number"},
		{"price zero", "0", "price_less_than must be greater than 0"},
		{"price negative", "-10", "price_less_than must be greater than 0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockProductService{
				ListProductsFunc: func(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, int64, error) {
					t.Error("service should not be called with invalid price filter")
					return []models.Product{}, 0, nil
				},
			}

			handler := NewCatalogHandler(mockService)

			req := httptest.NewRequest(http.MethodGet, "/catalog?price_less_than="+tt.priceValue, nil)
			w := httptest.NewRecorder()

			handler.ListProducts(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}

			var response map[string]string
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)

			}

			if response["error"] != tt.expectedError {
				t.Errorf("expected error '%s', got '%s'", tt.expectedError, response["error"])
			}
		})
	}
}

func TestCatalogHandler_GetProduct_Success(t *testing.T) {
	mockProduct := &models.Product{
		ID:    1,
		Code:  "PROD001",
		Price: decimal.NewFromFloat(100.00),
		Category: models.Category{
			ID:   1,
			Code: "CLOTHING",
			Name: "Clothing",
		},
		Variants: []models.Variant{
			{
				ID:        1,
				ProductID: 1,
				Name:      "Small",
				SKU:       "PROD001-S",
				Price:     decimal.NewFromFloat(100.00),
			},
			{
				ID:        2,
				ProductID: 1,
				Name:      "Large",
				SKU:       "PROD001-L",
				Price:     decimal.NewFromFloat(120.00),
			},
		},
	}

	mockService := &MockProductService{
		GetProductByCodeFunc: func(code string) (*models.Product, error) {
			if code != "PROD001" {
				t.Errorf("expected code 'PROD001', got '%s'", code)
			}
			return mockProduct, nil
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	w := httptest.NewRecorder()

	handler.GetProduct(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response models.Product
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Code != "PROD001" {
		t.Errorf("expected product code 'PROD001', got '%s'", response.Code)
	}

	if response.Category.Code != "CLOTHING" {
		t.Errorf("expected category code 'CLOTHING', got '%s'", response.Category.Code)
	}

	if len(response.Variants) != 2 {
		t.Errorf("expected 2 variants, got %d", len(response.Variants))
	}
}

func TestCatalogHandler_GetProduct_NotFound(t *testing.T) {
	mockService := &MockProductService{
		GetProductByCodeFunc: func(code string) (*models.Product, error) {
			return nil, errors.New("record not found")
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog/INVALID", nil)
	req.SetPathValue("code", "INVALID")
	w := httptest.NewRecorder()

	handler.GetProduct(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestCatalogHandler_GetProduct_MissingCode(t *testing.T) {
	mockService := &MockProductService{}
	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog/", nil)
	w := httptest.NewRecorder()

	handler.GetProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCatalogHandler_GetProduct_ServiceError(t *testing.T) {
	mockService := &MockProductService{
		GetProductByCodeFunc: func(code string) (*models.Product, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewCatalogHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	w := httptest.NewRecorder()

	handler.GetProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}
