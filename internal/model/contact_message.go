package model

import (
	"time"

	"gorm.io/gorm"
)

// ContactMessage merepresentasikan data pesan masuk dari formulir "Tinggalkan Pesan" di halaman Hubungi Kami.
type ContactMessage struct {
	ID         uint           `gorm:"primaryKey;autoIncrement"              json:"id"`
	FullName   string         `gorm:"column:full_name;type:varchar(150);not null" json:"full_name"`
	Email      string         `gorm:"type:varchar(255);not null"            json:"email"`
	Profession string         `gorm:"type:varchar(100);not null"            json:"profession"`
	Topic      string         `gorm:"type:varchar(100);not null"            json:"topic"`
	Message    string         `gorm:"type:text;not null"                    json:"message"`
	ReadAt     *time.Time     `gorm:"default:null"                          json:"read_at"`
	CreatedAt  time.Time      `                                             json:"created_at"`
	UpdatedAt  time.Time      `                                             json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index"                                 json:"-"`
}

// TableName menentukan nama tabel database untuk ContactMessage.
func (ContactMessage) TableName() string {
	return "contact_messages"
}
