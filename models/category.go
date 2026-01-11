package models

import (
	"encoding/json"

	"github.com/shopspring/decimal"
)

type Category struct {
	ID   uint   `gorm:"primaryKey"`
	Code string `gorm:"uniqueIndex;size:50;not null"`
	Name string `gorm:"size:100;not null"`
}

func (c *Category) TableName() string {
	return "categories"
}

type ProductDTO struct {
	ID       uint
	Code     string
	Price    decimal.Decimal
	Category json.RawMessage
	Variants json.RawMessage
}

type CategoryResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
