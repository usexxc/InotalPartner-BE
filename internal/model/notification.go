package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// JSONB merepresentasikan tipe data PostgreSQL JSONB yang kompatibel dengan database/sql dan json.Marshaler.
// Menggunakan implementasi standar driver.Valuer dan sql.Scanner tanpa memerlukan dependency pihak ketiga.
type JSONB map[string]interface{}

// Value mengonversi JSONB ke representasi database driver (driver.Valuer).
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	bytes, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(bytes), nil
}

// Scan mengonversi nilai dari database ke struct JSONB (sql.Scanner).
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = JSONB{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("tipe data tidak valid untuk JSONB")
	}

	if len(bytes) == 0 {
		*j = JSONB{}
		return nil
	}

	var result map[string]interface{}
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}

// Notification merepresentasikan catatan notifikasi dalam Global Notification System.
type Notification struct {
	ID             uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint           `gorm:"index:idx_notifications_user_read;index:idx_notifications_user_created;index:idx_notifications_user_idempotency,unique;not null" json:"user_id"`
	User           User           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	ActorID        *uint          `gorm:"index" json:"actor_id,omitempty"`
	Actor          *User          `gorm:"foreignKey:ActorID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"-"`
	Type           string         `gorm:"type:varchar(100);not null;index" json:"type"`
	Title          string         `gorm:"type:varchar(200);not null" json:"title"`
	Message        string         `gorm:"type:text;not null" json:"message"`
	Data           JSONB          `gorm:"type:jsonb;not null;default:'{}'" json:"data"`
	TargetType     string         `gorm:"type:varchar(50);not null" json:"target_type"`
	TargetKey      string         `gorm:"type:varchar(100);not null" json:"target_key"`
	TargetID       string         `gorm:"type:varchar(255);default:''" json:"target_id"`
	IdempotencyKey *string        `gorm:"type:varchar(150);index:idx_notifications_user_idempotency,unique" json:"idempotency_key,omitempty"`
	ReadAt         *time.Time     `gorm:"index:idx_notifications_user_read" json:"read_at"`
	CreatedAt      time.Time      `gorm:"index:idx_notifications_user_created,sort:desc" json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName menentukan nama tabel database untuk Notification.
func (Notification) TableName() string {
	return "notifications"
}
