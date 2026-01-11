package models

import (
	"context"

	"github.com/mytheresa/go-hiring-challenge/app/database"
	"gorm.io/gorm"
)

type CategoryRepo interface {
	FetchCategoryList() ([]Category, error)
	AddNewCategory(ctx context.Context, category *Category) error
}

type CategoryRepository struct {
	db       *gorm.DB
	executor database.Executor
}

func NewCategoryRepository(db *gorm.DB, exec database.Executor) *CategoryRepository {
	return &CategoryRepository{
		db:       db,
		executor: exec,
	}
}

/*
*
Fetch all Categpry list
*/
func (r *CategoryRepository) FetchCategoryList() ([]Category, error) {
	var categories []Category
	if err := r.db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *CategoryRepository) AddNewCategory(ctx context.Context, category *Category) error {
	//struct validator
	// if err := api.ValidateCategory(category); err != nil {
	// 	return err
	// }
	err := r.db.Save(category)
	return err.Error
}
