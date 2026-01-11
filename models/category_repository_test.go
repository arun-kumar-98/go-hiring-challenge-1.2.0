package models

import (
	"context"
	"database/sql"
	"log"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type mockExecutor struct {
	ExecFn func(ctx context.Context, query string, args ...any) error
}

func (m *mockExecutor) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return nil, m.ExecFn(ctx, query, args...)
}

func (m *mockExecutor) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return nil
}

func TestAddNewCategory_Success(t *testing.T) {
	mockExec := &mockExecutor{
		ExecFn: func(ctx context.Context, query string, args ...any) error {
			if args[0] != "ELECTRONIC" {
				t.Errorf("expected code ELEC, got %v", args[0])
			}
			if args[1] != "Electronics" {
				t.Errorf("expected name Electronics, got %v", args[1])
			}
			return nil
		},
	}

	repo := &CategoryRepository{
		executor: mockExec,
	}

	err := repo.AddNewCategory(context.Background(), &Category{
		Code: "ELECTRONIC",
		Name: "Electronic",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
func TestAddNewCategory_DBError(t *testing.T) {
	mockExec := &mockExecutor{
		ExecFn: func(ctx context.Context, query string, args ...any) error {
			return sql.ErrConnDone
		},
	}

	repo := &CategoryRepository{
		executor: mockExec,
	}

	err := repo.AddNewCategory(context.Background(), &Category{
		Code: "ELECTRONIC",
		Name: "Electronic",
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

/** IN MEMORY DB set up  checking in gorm is working or not**/

func setupTestDB(t *testing.T) *gorm.DB {
	// open in memory db sqlite db
	db, err := gorm.Open(sqlite.Open(":memory"), &gorm.Config{})
	if err != nil {
		log.Println("failled to open ", err)
	}

	// auto migration
	err = db.AutoMigrate(&Category{})
	if err != nil {
		log.Println("automigration failled", err)
	}
	return db

}
func TestFetchCategoryList_Success(t *testing.T) {
	db := setupTestDB(t)
	db.Create(&Category{Code: "ELEC", Name: "Electronics"})
	db.Create(&Category{Code: "FASH", Name: "Fashion"})

	repo := &CategoryRepository{
		db: db,
	}

	categories, err := repo.FetchCategoryList()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(categories) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(categories))
	}
}
