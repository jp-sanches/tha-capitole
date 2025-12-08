package categories

import (
    "net/http"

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