package repository

import (
	"ishadam-admin/internal/models"

	"gorm.io/gorm"
)

type ServiceRepository struct {
	db *gorm.DB
}

func NewServiceRepository(db *gorm.DB) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) List() ([]models.Service, error) {
	var items []models.Service
	err := r.db.Preload("Category").Order("id DESC").Find(&items).Error
	return items, err
}

func (r *ServiceRepository) Create(s *models.Service) error {
	return r.db.Create(s).Error
}

func (r *ServiceRepository) Update(id uint, updates map[string]any) error {
	return r.db.Model(&models.Service{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ServiceRepository) Delete(id uint) error {
	return r.db.Delete(&models.Service{}, id).Error
}

func (r *ServiceRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&models.Service{}).Count(&count).Error
	return count, err
}
