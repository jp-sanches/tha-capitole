package database

import (
	"github.com/mytheresa/go-hiring-challenge/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type ProductsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) *ProductsRepository {
	return &ProductsRepository{
		db: db,
	}
}

func (r *ProductsRepository) ListProducts(offset, limit int, category string, priceLessThan *decimal.Decimal) ([]models.Product, error) {
	var products []models.Product
	query := r.db.Preload("Variants").Preload("Category")

	query = r.applyFilters(query, category, priceLessThan)

	if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (r *ProductsRepository) CountProducts(category string, priceLessThan *decimal.Decimal) (int64, error) {
	var count int64
	query := r.db.Model(&models.Product{})

	query = r.applyFilters(query, category, priceLessThan)

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *ProductsRepository) GetProductByCode(code string) (*models.Product, error) {
    var product models.Product
    if err := r.db.Preload("Variants").Preload("Category").Where("code = ?", code).First(&product).Error; err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *ProductsRepository) applyFilters(query *gorm.DB, category string, priceLessThan *decimal.Decimal) *gorm.DB {
	if category != "" {
		query = query.Joins("JOIN product_categories ON products.category_id = product_categories.id").
			Where("product_categories.code = ?", category)
	}

	if priceLessThan != nil {
		query = query.Where("products.price < ?", priceLessThan)
	}

	return query
}
