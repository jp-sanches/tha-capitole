package categories

import (
	"bytes"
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

func TestCategoryHandler_CreateCategory_Success(t *testing.T) {
	mockService := &MockCategoryService{
		CreateCategoryFunc: func(req *CreateCategoryRequest) (*models.Category, error) {
			return &models.Category{
				ID:   1,
				Code: req.Code,
				Name: req.Name,
			}, nil
		},
	}

	handler := NewCategoryHandler(mockService)

	reqBody := CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}

	var response models.Category
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Code != "boots" {
		t.Errorf("expected category code 'boots', got %s", response.Code)
	}

	if response.Name != "Boots" {
		t.Errorf("expected category name 'Boots', got %s", response.Name)
	}
}

func TestCategoryHandler_CreateCategory_InvalidJSON(t *testing.T) {
	mockService := &MockCategoryService{}
	handler := NewCategoryHandler(mockService)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "invalid request body" {
		t.Errorf("expected error message 'invalid request body', got %s", response["error"])
	}
}

func TestCategoryHandler_CreateCategory_MissingCode(t *testing.T) {
	mockService := &MockCategoryService{
		CreateCategoryFunc: func(req *CreateCategoryRequest) (*models.Category, error) {
			return nil, ErrCodeRequired
		},
	}

	handler := NewCategoryHandler(mockService)

	reqBody := CreateCategoryRequest{
		Code: "",
		Name: "Boots",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "code is required" {
		t.Errorf("expected error message 'code is required', got %s", response["error"])
	}
}

func TestCategoryHandler_CreateCategory_MissingName(t *testing.T) {
	mockService := &MockCategoryService{
		CreateCategoryFunc: func(req *CreateCategoryRequest) (*models.Category, error) {
			return nil, ErrNameRequired
		},
	}

	handler := NewCategoryHandler(mockService)

	reqBody := CreateCategoryRequest{
		Code: "boots",
		Name: "",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "name is required" {
		t.Errorf("expected error message 'name is required', got %s", response["error"])
	}
}

func TestCategoryHandler_CreateCategory_AlreadyExists(t *testing.T) {
	mockService := &MockCategoryService{
		CreateCategoryFunc: func(req *CreateCategoryRequest) (*models.Category, error) {
			return nil, ErrCategoryExists
		},
	}

	handler := NewCategoryHandler(mockService)

	reqBody := CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status %d, got %d", http.StatusConflict, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response["error"] != "category with this code already exists" {
		t.Errorf("expected error message 'category with this code already exists', got %s", response["error"])
	}
}

func TestCategoryHandler_CreateCategory_ServiceError(t *testing.T) {
	mockService := &MockCategoryService{
		CreateCategoryFunc: func(req *CreateCategoryRequest) (*models.Category, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewCategoryHandler(mockService)

	reqBody := CreateCategoryRequest{
		Code: "boots",
		Name: "Boots",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/categories", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.CreateCategory(w, req)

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
