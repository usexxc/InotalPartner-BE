package model

import (
	"time"
)

// AboutCard merepresentasikan kartu pada bagian "Pilih yang Terbaik / Memberdayakan Bisnis" di halaman Tentang.
type AboutCard struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"              json:"id"`
	Title       string    `gorm:"type:varchar(150);not null"            json:"title"`
	Description string    `gorm:"type:varchar(2000);not null"           json:"description"`
	Icon        string    `gorm:"type:varchar(50);not null"             json:"icon"`
	URL         string    `gorm:"type:varchar(2048);not null"           json:"url"`
	SortOrder   int       `gorm:"not null"                              json:"sort_order"`
	CreatedAt   time.Time `                                             json:"created_at"`
	UpdatedAt   time.Time `                                             json:"updated_at"`
}

// TableName menentukan nama tabel database untuk AboutCard.
func (AboutCard) TableName() string {
	return "about_cards"
}
