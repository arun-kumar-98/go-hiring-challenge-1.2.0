package models

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/mytheresa/go-hiring-challenge/app/database"
	"gorm.io/gorm"
)

type ProductRepository interface {
	GetAllProducts(offset, limit int, category string, priceLessThan float64) ([]Product, int64, error)
	GetProductDetails(ctx context.Context, code string) (*Product, error)
}

type ProductsRepository struct {
	db        *gorm.DB
	execector database.Executor
}

func NewProductsRepository(db *gorm.DB, exec database.Executor) *ProductsRepository {
	return &ProductsRepository{
		db:        db,
		execector: exec,
	}
}

/*
Fetch All Products
*/
func (r *ProductsRepository) GetAllProducts(offset, limit int, category string, priceLessThan float64) ([]Product, int64, error) {
	var products []Product
	var total int64
	query := r.db.Model(&Product{}).
		Preload("Category").
		Preload("Variants", func(db *gorm.DB) *gorm.DB {
			return db.Select(`
			product_variants.id,
			product_variants.product_id,
			product_variants.name,
			product_variants.sku,
			COALESCE(NULLIF(product_variants.price, 0), products.price) AS price
		`).Joins("JOIN products ON products.id = product_variants.product_id")
		})

	// Filtering
	if category != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.code = ?", category)
	}

	if priceLessThan > 0 {
		query = query.Where("products.price < ?", priceLessThan)
	}

	// Count before pagination
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply offset/limit
	if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

/*
fetch product dettails by product code
*/
func (r *ProductsRepository) GetProductDetails(ctx context.Context, code string) (*Product, error) {
	const query = `SELECT
	    p.id,
	    p.code,
	    p.price,
	    json_build_object(
	        'id', c.id,
	        'code', c.code,
	        'name', c.name
	    ) AS category,
	    COALESCE(
	        json_agg(
	            json_build_object(
	                'id', pv.id,
	                'name', pv.name,
	                'productId', pv.product_id,
	                'sku', pv.sku,
	                'price', COALESCE(pv.price, p.price)
	            )
	        ) FILTER (WHERE pv.id IS NOT NULL),
	        '[]'::json
	    ) AS variants
	FROM products p
	LEFT JOIN categories c ON c.id = p.category_id
	LEFT JOIN product_variants pv ON pv.product_id = p.id
	WHERE p.code = $1
	GROUP BY p.id, c.id, c.code, c.name;`

	var dto ProductDTO

	err := r.execector.QueryRowContext(ctx, query, code).
		Scan(&dto.ID, &dto.Code, &dto.Price, &dto.Category, &dto.Variants)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	product := Product{
		ID:    dto.ID,
		Code:  dto.Code,
		Price: dto.Price,
	}

	if err := json.Unmarshal(dto.Category, &product.Category); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dto.Variants, &product.Variants); err != nil {
		return nil, err
	}

	return &product, nil
}
