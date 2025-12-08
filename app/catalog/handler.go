package catalog

import (
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
)

type CatalogHandler struct {
	productService ProductService
}

func NewCatalogHandler(productService ProductService) *CatalogHandler {
	return &CatalogHandler{
		productService: productService,
	}
}

func (h *CatalogHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.productService.ListProducts()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "Failed to fetch products")
		return
	}

	api.OKResponse(w, products)
}
