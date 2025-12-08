package categories

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/models"
)

func TestCategoryHandler_ListCategories_Success(t *testing.T) {
	mockCategories := []models.Category{
		{ID: 1, Code: "boots", Name: "Boots"},
		{ID: 2, Code: "sandals", Name: "Sandals"},
	}

	mockService := &MockCategoryService{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return mockCategories, nil
		},
	}

	handler := NewCategoryHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	w := httptest.NewRecorder()

	handler.ListCategories(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var response ListCategoriesResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Categories) != 2 {
		t.Errorf("expected 2 categories, got %d", len(response.Categories))
	}

	if response.Categories[0].Code != "boots" {
		t.Errorf("expected first category code 'boots', got %s", response.Categories[0].Code)
	}
}

func TestCategoryHandler_ListCategories_ServiceError(t *testing.T) {
	mockService := &MockCategoryService{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewCategoryHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	w := httptest.NewRecorder()

	handler.ListCategories(w, req)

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

func TestCategoryHandler_ListCategories_Empty(t *testing.T) {
	mockService := &MockCategoryService{
		ListCategoriesFunc: func() ([]models.Category, error) {
			return []models.Category{}, nil
		},
	}

	handler := NewCategoryHandler(mockService)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	w := httptest.NewRecorder()

	handler.ListCategories(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response ListCategoriesResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(response.Categories) != 0 {
		t.Errorf("expected 0 categories, got %d", len(response.Categories))
	}
}
