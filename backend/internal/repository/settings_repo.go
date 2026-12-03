package repository

import (
	"ishadam-admin/internal/models"

	"gorm.io/gorm"
)

type SettingsRepository struct {
	db *gorm.DB
}

func NewSettingsRepository(db *gorm.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

func (r *SettingsRepository) Get() (*models.SiteSettings, error) {
	var s models.SiteSettings
	err := r.db.First(&s).Error
	if err == gorm.ErrRecordNotFound {
		s = models.SiteSettings{
			WhatsAppURL: "https://wa.me/918138881308",
			Phone:       "+91-8138881308",
			Email:       "saneejjaa@ishadam.com",
			Location:    "Trivandrum, Kerala, India",
		}
		if createErr := r.db.Create(&s).Error; createErr != nil {
			return nil, createErr
		}
		return &s, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SettingsRepository) Update(s *models.SiteSettings) error {
	return r.db.Save(s).Error
}
