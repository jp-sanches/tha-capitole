package database

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCategoryRepository_ListCategories_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	repo := NewCategoriesRepository(gormDB)

	categoryRows := sqlmock.NewRows([]string{"id", "code", "name"}).
		AddRow(1, "boots", "Boots").
		AddRow(2, "sandals", "Sandals").
		AddRow(3, "sneakers", "Sneakers")

	mock.ExpectQuery(`SELECT \* FROM "product_categories"`).
		WillReturnRows(categoryRows)

	result, err := repo.ListCategories()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(result) != 3 {
		t.Errorf("expected 3 categories, got %d", len(result))
	}

	if result[0].Code != "boots" {
		t.Errorf("expected first category code 'boots', got %s", result[0].Code)
	}

	if result[0].Name != "Boots" {
		t.Errorf("expected first category name 'Boots', got %s", result[0].Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_ListCategories_Empty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock: %v", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	repo := NewCategoriesRepository(gormDB)

	categoryRows := sqlmock.NewRows([]string{"id", "code", "name"})

	mock.ExpectQuery(`SELECT \* FROM "product_categories"`).
		WillReturnRows(categoryRows)

	result, err := repo.ListCategories()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if len(result) != 0 {
		t.Errorf("expected 0 categories, got %d", len(result))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
