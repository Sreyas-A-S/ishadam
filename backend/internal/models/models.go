package models

import "time"

// AdminUser represents an admin account stored in PostgreSQL.
type AdminUser struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:80;uniqueIndex;not null" json:"username"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Category represents a product, service, or crystal category (with optional parent for subcategories).
type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:120;not null" json:"name"`
	Slug      string    `gorm:"size:140;uniqueIndex;not null" json:"slug"`
	Type      string    `gorm:"size:20;not null;default:product" json:"type"` // "product", "service", or "crystal"
	ParentID  *uint     `gorm:"index" json:"parent_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Product represents an item in the store.
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:160;not null" json:"name"`
	CategoryID  uint      `gorm:"not null;index" json:"category_id"`
	Category    Category  `gorm:"foreignKey:CategoryID" json:"category"`
	Price       float64   `gorm:"type:numeric(10,2);not null;default:0" json:"price"`
	Stock       int       `gorm:"not null;default:0" json:"stock"`
	Status      string    `gorm:"size:20;not null;default:active" json:"status"` // "active" or "inactive"
	ImageURL    string    `gorm:"size:500" json:"image_url"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Service represents a service offering.
type Service struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:160;not null" json:"name"`
	CategoryID  uint      `gorm:"not null;index" json:"category_id"`
	Category    Category  `gorm:"foreignKey:CategoryID" json:"category"`
	Price       float64   `gorm:"type:numeric(10,2);not null;default:0" json:"price"`
	Duration    string    `gorm:"size:60" json:"duration"`
	Status      string    `gorm:"size:20;not null;default:active" json:"status"` // "active" or "inactive"
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SiteSettings stores global public site configuration.
type SiteSettings struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	InstagramURL string    `gorm:"size:500" json:"instagram_url"`
	YouTubeURL   string    `gorm:"size:500" json:"youtube_url"`
	FacebookURL  string    `gorm:"size:500" json:"facebook_url"`
	WhatsAppURL  string    `gorm:"size:500" json:"whatsapp_url"`
	Phone        string    `gorm:"size:60" json:"phone"`
	Email        string    `gorm:"size:160" json:"email"`
	Location     string    `gorm:"size:255" json:"location"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Crystal represents a healing crystal item with category/subcategory and rich description.
type Crystal struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	Title         string    `gorm:"size:160;not null" json:"title"`
	CategoryID    uint      `gorm:"not null;index" json:"category_id"`
	Category      Category  `gorm:"foreignKey:CategoryID" json:"category"`
	SubcategoryID *uint     `gorm:"index" json:"subcategory_id"`
	Subcategory   *Category `gorm:"foreignKey:SubcategoryID" json:"subcategory"`
	Price         float64   `gorm:"type:numeric(10,2);not null;default:0" json:"price"`
	Description   string    `gorm:"type:text" json:"description"`
	ImageURL      string    `gorm:"size:500" json:"image_url"`
	Status        string    `gorm:"size:20;not null;default:active" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
