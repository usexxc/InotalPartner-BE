package model

import (
	"time"
)

// Partner merepresentasikan logo/identitas mitra pada beranda.
type Partner struct {
	ID         uint      `gorm:"primaryKey;autoIncrement"              json:"id"`
	Name       string    `gorm:"type:varchar(150);not null"            json:"name"`
	LogoURL    string    `gorm:"type:varchar(2048);default:''"         json:"logo_url"`
	WebsiteURL string    `gorm:"type:varchar(2048);default:''"         json:"website_url"`
	SortOrder  int       `gorm:"default:0;not null"                    json:"sort_order"`
	IsActive   bool      `gorm:"default:false;not null"                json:"is_active"`
	CreatedAt  time.Time `                                             json:"created_at"`
	UpdatedAt  time.Time `                                             json:"updated_at"`
}

// TableName menentukan nama tabel database untuk Partner.
func (Partner) TableName() string {
	return "partners"
}
