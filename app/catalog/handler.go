package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/models"
)

type CatalogHandler struct {
	repo *models.ProductsRepository
}

func NewCatalogHandler(r *models.ProductsRepository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleFetchProductList(w http.ResponseWriter, r *http.Request) {
	// --- Parse Query Params ---
	q := r.URL.Query()

	offset, _ := strconv.Atoi(q.Get("offset"))
	limit, _ := strconv.Atoi(q.Get("limit"))

	if offset < 0 {
		offset = 0
	}

	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	categoryFilter := q.Get("category")
	priceLessThanStr := q.Get("priceLessThan")

	var priceLessThan float64
	if priceLessThanStr != "" {
		priceLessThan, _ = strconv.ParseFloat(priceLessThanStr, 64)
	}

	// --- Fetch Data From Repo ---
	products, total, err := h.repo.GetAllProducts(offset, limit, categoryFilter, priceLessThan)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// --- Map Response ---
	resp := models.CatalogResponse{
		Total:    total,
		Products: make([]models.ProductResponse, len(products)),
	}

	for i, p := range products {
		//varianst responses
		variantResp := make([]models.Variant, len(p.Variants))

		for j, v := range p.Variants {
			variantResp[j] = models.Variant{ID: v.ID, ProductID: v.ProductID, Name: v.Name, SKU: v.SKU, Price: v.Price}
		}

		resp.Products[i] = models.ProductResponse{
			Code:  p.Code,
			Price: p.Price.InexactFloat64(),
			Category: models.CategoryResponse{
				Code: p.Category.Code,
				Name: p.Category.Name,
			}, Varinats: variantResp,
		}
	}

	// --- Return Response ---
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *CatalogHandler) HandleFetchProductByCode(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	// fetch data from repo
	product, err := h.repo.GetProductDetails(context.Background(), code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)

	}
	// response
	w.Header().Set("Content-type", "application.json")
	json.NewEncoder(w).Encode(product)

}
