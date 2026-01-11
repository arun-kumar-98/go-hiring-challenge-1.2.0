package models

import (
	"github.com/shopspring/decimal"
)

// Product represents a product in the catalog.
// It includes a unique code and a price.
type Product struct {
	ID    uint            `gorm:"primaryKey"`
	Code  string          `gorm:"uniqueIndex;not null"`
	Price decimal.Decimal `gorm:"type:decimal(10,2);not null"`

	CategoryID uint
	Category   Category `gorm:"foreignKey:CategoryID"`

	Variants []Variant `gorm:"foreignKey:ProductID"`
}

func (p *Product) TableName() string {
	return "products"
}

type ProductResponse struct {
	Code     string           `json:"code"`
	Price    float64          `json:"price"`
	Category CategoryResponse `json:"category"`
	Varinats []Variant        `json:"variants"`
}

type CatalogResponse struct {
	Total    int64             `json:"total"`
	Products []ProductResponse `json:"products"`
	Variants Variant           `json:"variants"`
}
