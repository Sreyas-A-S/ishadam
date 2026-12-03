package repository

import (
	"ishadam-admin/internal/models"

	"gorm.io/gorm"
)

type CrystalRepository struct {
	db *gorm.DB
}

func NewCrystalRepository(db *gorm.DB) *CrystalRepository {
	return &CrystalRepository{db: db}
}

func (r *CrystalRepository) List() ([]models.Crystal, error) {
	var items []models.Crystal
	err := r.db.Preload("Category").Preload("Subcategory").Order("id DESC").Find(&items).Error
	return items, err
}

func (r *CrystalRepository) FindByID(id uint) (*models.Crystal, error) {
	var item models.Crystal
	err := r.db.Preload("Category").Preload("Subcategory").First(&item, id).Error
	return &item, err
}

func (r *CrystalRepository) Create(c *models.Crystal) error {
	return r.db.Create(c).Error
}

func (r *CrystalRepository) Update(c *models.Crystal) error {
	return r.db.Save(c).Error
}

func (r *CrystalRepository) Delete(id uint) error {
	return r.db.Delete(&models.Crystal{}, id).Error
}

func (r *CrystalRepository) ListCrystalCategories() ([]models.Category, error) {
	var cats []models.Category
	err := r.db.Where("type = ?", "crystal").Order("parent_id NULLS FIRST, id ASC").Find(&cats).Error
	return cats, err
}
