package catalog

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/app/api"
	"github.com/mytheresa/go-hiring-challenge/models"
)

type CategoryHandler struct {
	repo *models.CategoryRepository
}

func NewCategoryHandler(r *models.CategoryRepository) *CategoryHandler {
	return &CategoryHandler{
		repo: r,
	}
}

/*handler for */
func (ch *CategoryHandler) FetchCategoryList(w http.ResponseWriter, r *http.Request) {

	categories, err := ch.repo.FetchCategoryList()
	if err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}
	api.OKResponse(w, categories)
}

// add new category
func (ch *CategoryHandler) AddCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	body := r.Body
	defer r.Body.Close()

	if err := json.NewDecoder(body).Decode(&category); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// vaidation of category
	if err := api.ValidateCategory(&category); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "category code or name is mendatory")
		return
	}

	if err := ch.repo.AddNewCategory(context.Background(), &category); err != nil {
		api.ErrorResponse(w, http.StatusInternalServerError, "Failled to add category")
		return
	}
	api.OKResponse(w, "Category added successfully")

}
