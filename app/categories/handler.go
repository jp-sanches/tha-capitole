package categories

import (
    "encoding/json"
    "errors"
    "net/http"
    "strings"

    "github.com/mytheresa/go-hiring-challenge/app/api"
    "github.com/mytheresa/go-hiring-challenge/models"
)

type CategoryHandler struct {
    service CategoryService
}

func NewCategoryHandler(service CategoryService) *CategoryHandler {
    return &CategoryHandler{
        service: service,
    }
}

type ListCategoriesResponse struct {
    Categories []models.Category `json:"categories"`
}

func (h *CategoryHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
    categories, err := h.service.ListCategories()
    if err != nil {
        api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
        return
    }

    response := ListCategoriesResponse{
        Categories: categories,
    }

    api.OKResponse(w, response)
}

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
    var req CreateCategoryRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        api.ErrorResponse(w, http.StatusBadRequest, "invalid request body")
        return
    }

    category, err := h.service.CreateCategory(&req)
    if err != nil {
        if errors.Is(err, ErrCodeRequired) || errors.Is(err, ErrNameRequired) {
            api.ErrorResponse(w, http.StatusBadRequest, err.Error())
            return
        }
        if errors.Is(err, ErrCategoryExists) {
            api.ErrorResponse(w, http.StatusConflict, err.Error())
            return
        }
        if strings.Contains(err.Error(), "duplicate key") {
            api.ErrorResponse(w, http.StatusConflict, "category with this code already exists")
            return
        }
        api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(category)
}