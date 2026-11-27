package model

import (
	"time"
)

type Company struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint      `gorm:"uniqueIndex;not null"     json:"user_id"`
	User        User      `gorm:"foreignKey:UserID"        json:"-"`
	CompanyName string    `gorm:"type:varchar(200);not null;default:''" json:"company_name"`
	LogoURL     string    `gorm:"type:text;default:''"     json:"logo_url"`
	Address     string    `gorm:"type:text;default:''"     json:"address"`
	Email       string    `gorm:"type:varchar(255);default:''" json:"email"`
	PhoneNumber string    `gorm:"type:varchar(50);default:''"  json:"phone_number"`
	Website     string    `gorm:"type:varchar(255);default:''" json:"website"`
	Description string    `gorm:"type:text;default:''"     json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Company) TableName() string {
	return "companies"
}

