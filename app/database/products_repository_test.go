package database

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/shopspring/decimal"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestProductsRepository_ListProducts_PreloadsCategory(t *testing.T) {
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

	repo := NewProductsRepository(gormDB)

	variantRows := sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"}).
		AddRow(1, 1, "Variant A", "SKU001A", decimal.NewFromFloat(11.99))

	categoryRows := sqlmock.NewRows([]string{"id", "code", "name"}).
		AddRow(1, "CLOTHING", "Clothing").
		AddRow(2, "SHOES", "Shoes")

	productRows := sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
		AddRow(1, "PROD001", decimal.NewFromFloat(10.99), 1).
		AddRow(2, "PROD002", decimal.NewFromFloat(12.49), 2)

	mock.ExpectQuery(`SELECT \* FROM "products"`).
		WillReturnRows(productRows)

	mock.ExpectQuery(`SELECT \* FROM "product_categories" WHERE "product_categories"\."id" IN \(\$1,\$2\)`).
		WithArgs(1, 2).
		WillReturnRows(categoryRows)

	mock.ExpectQuery(`SELECT \* FROM "product_variants" WHERE "product_variants"\."product_id" IN \(\$1,\$2\)`).
		WithArgs(1, 2).
		WillReturnRows(variantRows)

	products, err := repo.ListProducts(0, 10, "", nil)
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}

	if len(products) != 2 {
		t.Errorf("expected 2 products, got %d", len(products))
	}

	if products[0].Category.Code != "CLOTHING" {
		t.Errorf("expected product 0 category code 'CLOTHING', got %s", products[0].Category.Code)
	}
	if products[0].Category.Name != "Clothing" {
		t.Errorf("expected product 0 category name 'Clothing', got %s", products[0].Category.Name)
	}

	if products[1].Category.Code != "SHOES" {
		t.Errorf("expected product 1 category code 'SHOES', got %s", products[1].Category.Code)
	}
	if products[1].Category.Name != "Shoes" {
		t.Errorf("expected product 1 category name 'Shoes', got %s", products[1].Category.Name)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductsRepository_ListProducts_WithPagination(t *testing.T) {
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

	repo := NewProductsRepository(gormDB)

	categoryRows := sqlmock.NewRows([]string{"id", "code", "name"}).
		AddRow(1, "CLOTHING", "Clothing")

	productRows := sqlmock.NewRows([]string{"id", "code", "price", "category_id"}).
		AddRow(3, "PROD003", decimal.NewFromFloat(15.99), 1)

	variantRows := sqlmock.NewRows([]string{"id", "product_id", "name", "sku", "price"})

	mock.ExpectQuery(`SELECT \* FROM "products" LIMIT \$1 OFFSET \$2`).
		WithArgs(5, 2).
		WillReturnRows(productRows)

	mock.ExpectQuery(`SELECT \* FROM "product_categories" WHERE "product_categories"\."id" = \$1`).
		WithArgs(1).
		WillReturnRows(categoryRows)

	mock.ExpectQuery(`SELECT \* FROM "product_variants" WHERE "product_variants"\."product_id" = \$1`).
		WithArgs(3).
		WillReturnRows(variantRows)

	products, err := repo.ListProducts(2, 5, "", nil)
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}

	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	if products[0].Code != "PROD003" {
		t.Errorf("expected product code 'PROD003', got %s", products[0].Code)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}

func TestProductsRepository_CountProducts(t *testing.T) {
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

	repo := NewProductsRepository(gormDB)

	countRows := sqlmock.NewRows([]string{"count"}).
		AddRow(42)

	mock.ExpectQuery(`SELECT count\(\*\) FROM "products"`).
		WillReturnRows(countRows)

	count, err := repo.CountProducts("", nil)
	if err != nil {
		t.Fatalf("CountProducts() error = %v", err)
	}

	if count != 42 {
		t.Errorf("expected count 42, got %d", count)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %v", err)
	}
}
