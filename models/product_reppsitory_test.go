package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/shopspring/decimal"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupProductTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}

	err = db.AutoMigrate(
		&Category{},
		&Product{},
		&Variant{},
	)
	if err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	return db
}

func TestGetProductDetails_Success(t *testing.T) {
	// --- setup sqlmock ---
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer sqlDB.Close()

	repo := &ProductsRepository{
		db:        &gorm.DB{}, // not used here
		execector: sqlDB,
	}

	categoryJSON, _ := json.Marshal(map[string]any{
		"id":   1,
		"code": "CAT1",
		"name": "Category",
	})

	variantsJSON, _ := json.Marshal([]map[string]any{
		{
			"id":        10,
			"name":      "Variant A",
			"productId": 1,
			"sku":       "SKU-1",
			"price":     100,
		},
	})

	rows := sqlmock.NewRows([]string{
		"id", "code", "price", "category", "variants",
	}).AddRow(
		1,
		"PROD1",
		100,
		categoryJSON,
		variantsJSON,
	)

	mock.ExpectQuery("SELECT").
		WithArgs("PROD1").
		WillReturnRows(rows)

	// --- execute ---
	product, err := repo.GetProductDetails(context.Background(), "PROD1")

	// --- assert ---
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if product == nil {
		t.Fatal("expected product, got nil")
	}

	if product.Code != "PROD1" {
		t.Errorf("expected code PROD1, got %s", product.Code)
	}

	if len(product.Variants) != 1 {
		t.Errorf("expected 1 variant, got %d", len(product.Variants))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

// for no recrod found case
func TestGetProductDetails_NotFound(t *testing.T) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer sqlDB.Close()

	repo := &ProductsRepository{
		db:        &gorm.DB{},
		execector: sqlDB,
	}

	mock.ExpectQuery("SELECT").
		WithArgs("UNKNOWN").
		WillReturnError(sql.ErrNoRows)

	product, err := repo.GetProductDetails(context.Background(), "UNKNOWN")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if product != nil {
		t.Fatalf("expected nil product, got %+v", product)
	}
}

// filter cases
func TestGetAllProducts_FilterByCategory(t *testing.T) {
	db := setupProductTestDB(t)

	cat1 := Category{Code: "CAT1", Name: "Category1"}
	cat2 := Category{Code: "CAT2", Name: "Category2"}
	db.Create(&cat1)
	db.Create(&cat2)

	db.Create(&Product{Code: "P1", Price: decimal.NewFromFloat(100.10), CategoryID: cat1.ID})
	db.Create(&Product{Code: "P2", Price: decimal.NewFromFloat(200.20), CategoryID: cat2.ID})

	repo := &ProductsRepository{db: db}

	products, total, err := repo.GetAllProducts(0, 10, "CAT1", 0)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if total != 1 {
		t.Fatalf("expected total 1, got %d", total)
	}

	if products[0].Code != "P1" {
		t.Fatalf("unexpected product %s", products[0].Code)
	}
}
