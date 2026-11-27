package model

import (
	"time"
)

type CompanyCollaboration struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	User         User      `gorm:"foreignKey:UserID" json:"-"`
	Title        string    `gorm:"type:varchar(150);not null" json:"title"`
	Company      string    `gorm:"type:varchar(150);not null" json:"company"`
	Location     string    `gorm:"type:varchar(150);not null" json:"location"`
	ContactEmail string    `gorm:"type:varchar(254);not null" json:"contact_email"`
	Category     string    `gorm:"type:varchar(100);not null" json:"category"`
	Partner      string    `gorm:"type:varchar(150);not null" json:"partner"`
	Budget       int64     `gorm:"type:bigint;default:0" json:"budget"`
	Benefit      string    `gorm:"type:varchar(100);not null" json:"benefit"`
	StartDate    string    `gorm:"type:varchar(10);not null" json:"start_date"` // YYYY-MM-DD
	EndDate      string    `gorm:"type:varchar(10);not null" json:"end_date"`   // YYYY-MM-DD
	Description  string    `gorm:"type:text;not null" json:"description"`
	Requirements string    `gorm:"type:text;not null" json:"requirements"`
	Status       string    `gorm:"type:varchar(50);not null;default:'draft'" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (CompanyCollaboration) TableName() string {
	return "company_collaborations"
}
