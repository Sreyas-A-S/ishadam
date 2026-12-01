package repository

import (
	"ishadam-admin/internal/models"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) List() ([]models.Category, error) {
	var items []models.Category
	err := r.db.Order("id DESC").Find(&items).Error
	return items, err
}

func (r *CategoryRepository) ListByType(catType string) ([]models.Category, error) {
	var items []models.Category
	err := r.db.Where("type = ?", catType).Order("name ASC").Find(&items).Error
	return items, err
}

func (r *CategoryRepository) Create(c *models.Category) error {
	return r.db.Create(c).Error
}

func (r *CategoryRepository) Update(id uint, updates map[string]any) error {
	return r.db.Model(&models.Category{}).Where("id = ?", id).Updates(updates).Error
}

func (r *CategoryRepository) Delete(id uint) error {
	return r.db.Delete(&models.Category{}, id).Error
}

func (r *CategoryRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Category{}).Count(&count).Error
	return count, err
}
