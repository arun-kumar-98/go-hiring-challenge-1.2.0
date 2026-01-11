package api

import (
	"errors"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/models"
)

var (
	ErrCategoryCodeRequired = errors.New("category code is required")
	ErrCategoryNameRequired = errors.New("category name is required")
	ErrCategoryCodeTooLong  = errors.New("category code must be at most 50 characters")
	ErrCategoryNameTooLong  = errors.New("category name must be at most 100 characters")
)

func ValidateCategory(c *models.Category) error {
	if c == nil {
		return errors.New("category cannot be nil")
	}

	c.Code = strings.TrimSpace(c.Code)
	c.Name = strings.TrimSpace(c.Name)

	if c.Code == "" {
		return ErrCategoryCodeRequired
	}

	if len(c.Code) > 50 {
		return ErrCategoryCodeTooLong
	}

	if c.Name == "" {
		return ErrCategoryNameRequired
	}

	if len(c.Name) > 100 {
		return ErrCategoryNameTooLong
	}

	return nil
}
