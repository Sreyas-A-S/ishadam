package database

import (
	"fmt"
	"ishadam-admin/internal/config"
	"ishadam-admin/internal/models"
	"regexp"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

var validDBName = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)

// Connect ensures the target PostgreSQL database exists, connects, and runs auto-migrations.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	if err := ensureDatabase(cfg); err != nil {
		return nil, err
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}

	if err := db.AutoMigrate(&models.AdminUser{}, &models.Category{}, &models.Product{}, &models.Service{}, &models.SiteSettings{}); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	if err := seedAdminUser(db); err != nil {
		return nil, fmt.Errorf("seed admin user: %w", err)
	}

	return db, nil
}

func seedAdminUser(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.AdminUser{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("changeme123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return db.Create(&models.AdminUser{
		Username:     "admin",
		PasswordHash: string(hash),
	}).Error
}

func ensureDatabase(cfg *config.Config) error {
	if !validDBName.MatchString(cfg.DBName) {
		return fmt.Errorf("invalid database name: %s", cfg.DBName)
	}

	adminDSN := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=postgres port=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost, cfg.DBUser, cfg.DBPass, cfg.DBPort, cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(adminDSN), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect postgres admin db: %w", err)
	}

	var exists int
	if err := db.Raw("SELECT 1 FROM pg_database WHERE datname = ?", cfg.DBName).Scan(&exists).Error; err != nil {
		return fmt.Errorf("check database existence: %w", err)
	}

	if exists == 0 {
		if err := db.Exec(fmt.Sprintf(`CREATE DATABASE "%s"`, cfg.DBName)).Error; err != nil {
			return fmt.Errorf("create database %s: %w", cfg.DBName, err)
		}
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}
