package model

import (
	"time"
)

// PushSubscription merepresentasikan langganan Web Push browser per perangkat pengguna.
type PushSubscription struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint      `gorm:"index:idx_push_subscriptions_user_id;not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Endpoint  string    `gorm:"type:text;uniqueIndex:idx_push_subscriptions_endpoint;not null" json:"endpoint"`
	P256dh    string    `gorm:"type:text;not null" json:"p256dh"`
	Auth      string    `gorm:"type:text;not null" json:"auth"`
	UserAgent string    `gorm:"type:text;default:''" json:"user_agent"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName menentukan nama tabel database untuk PushSubscription.
func (PushSubscription) TableName() string {
	return "push_subscriptions"
}
