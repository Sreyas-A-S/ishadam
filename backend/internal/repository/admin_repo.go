package repository

import (
	"ishadam-admin/internal/models"

	"gorm.io/gorm"
)

type AdminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) *AdminRepository {
	return &AdminRepository{db: db}
}

func (r *AdminRepository) FindByUsername(username string) (*models.AdminUser, error) {
	var user models.AdminUser
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *AdminRepository) UpdatePassword(username, newPasswordHash string) error {
	return r.db.Model(&models.AdminUser{}).
		Where("username = ?", username).
		Update("password_hash", newPasswordHash).Error
}
