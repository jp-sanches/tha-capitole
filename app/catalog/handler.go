package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CatalogHandler struct {
	service ProductService
}

func NewCatalogHandler(service ProductService) *CatalogHandler {
	return &CatalogHandler{
		service: service,
	}
}

type ListProductsResponse struct {
	Products []models.Product `json:"products"`
	Total    int64            `json:"total"`
	Offset   int              `json:"offset"`
	Limit    int              `json:"limit"`
}

func (h *CatalogHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	pagination, err := api.ParsePaginationParams(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	filters, err := api.ParseFilterParams(r)
	if err != nil {
		api.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	products, total, err := h.service.ListProducts(pagination.Offset, pagination.Limit, filters.Category, filters.PriceLessThan)
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := ListProductsResponse{
		Products: products,
		Total:    total,
		Offset:   pagination.Offset,
		Limit:    pagination.Limit,
	}

	api.OKResponse(w, response)
}

func (h *CatalogHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
    code := r.PathValue("code")
    if code == "" {
        api.ErrorResponse(w, http.StatusBadRequest, "product code is required")
        return
    }

    product, err := h.service.GetProductByCode(code)
    if err != nil {
        if err.Error() == "record not found" {
            api.ErrorResponse(w, http.StatusNotFound, "product not found")
            return
        }
        api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
        return
    }

    api.OKResponse(w, product)
}