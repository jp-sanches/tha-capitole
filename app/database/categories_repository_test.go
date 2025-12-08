package database

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/mytheresa/go-hiring-challenge/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestCategoriesRepository_ListCategories_Success(t *testing.T) {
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

func TestCategoriesRepository_ListCategories_Empty(t *testing.T) {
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

func TestCategoriesRepository_CreateCategory_Success(t *testing.T) {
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

	category := &models.Category{
		Code: "boots",
		Name: "Boots",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "product_categories"`).
		WithArgs(category.Code, category.Name).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err = repo.CreateCategory(category)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoriesRepository_CreateCategory_DuplicateCode(t *testing.T) {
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

	category := &models.Category{
		Code: "boots",
		Name: "Boots",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(`INSERT INTO "product_categories"`).
		WithArgs(category.Code, category.Name).
		WillReturnError(errors.New("duplicate key value violates unique constraint"))
	mock.ExpectRollback()

	err = repo.CreateCategory(category)
	if err == nil {
		t.Error("expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoriesRepository_GetCategoryByCode_Success(t *testing.T) {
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
		AddRow(1, "boots", "Boots")

	mock.ExpectQuery(`SELECT \* FROM "product_categories" WHERE code = \$1`).
		WithArgs("boots", 1).
		WillReturnRows(categoryRows)

	result, err := repo.GetCategoryByCode("boots")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if result.Code != "boots" {
		t.Errorf("expected category code 'boots', got %s", result.Code)
	}

	if result.Name != "Boots" {
		t.Errorf("expected category name 'Boots', got %s", result.Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestCategoryRepository_GetCategoryByCode_NotFound(t *testing.T) {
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

    mock.ExpectQuery(`SELECT \* FROM "product_categories" WHERE code = \$1 ORDER BY "product_categories"\."id" LIMIT \$2`).
        WithArgs("nonexistent", 1).
        WillReturnError(gorm.ErrRecordNotFound)

    result, err := repo.GetCategoryByCode("nonexistent")
    if err == nil {
        t.Error("expected error, got nil")
    }

    if result != nil {
        t.Errorf("expected nil result, got %v", result)
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Errorf("unfulfilled expectations: %v", err)
    }
}