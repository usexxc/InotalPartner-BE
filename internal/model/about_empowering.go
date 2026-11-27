package model

import (
	"time"
)

// AboutEmpowering merepresentasikan konfigurasi singleton bagian "Memberdayakan Bisnis" pada halaman Tentang.
type AboutEmpowering struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"              json:"id"`
	SingletonKey string   `gorm:"type:varchar(20);uniqueIndex;not null;default:'default'" json:"-"`
	Label       string    `gorm:"type:varchar(60);not null"             json:"label"`
	Title       string    `gorm:"type:varchar(150);not null"            json:"title"`
	TitleAccent string    `gorm:"type:varchar(100);default:''"          json:"title_accent"`
	CreatedAt   time.Time `                                             json:"created_at"`
	UpdatedAt   time.Time `                                             json:"updated_at"`
}

// TableName menentukan nama tabel database untuk AboutEmpowering.
func (AboutEmpowering) TableName() string {
	return "about_empowerings"
}
