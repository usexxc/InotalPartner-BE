package repository

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"inotal-be/internal/model"
)

type PushSubscriptionRepository struct {
	db *gorm.DB
}

func NewPushSubscriptionRepository(db *gorm.DB) *PushSubscriptionRepository {
	return &PushSubscriptionRepository{db: db}
}

// Create menyimpan data push subscription baru ke database.
// Menghormati unique constraint pada field endpoint.
func (r *PushSubscriptionRepository) Create(subscription *model.PushSubscription) error {
	return r.db.Create(subscription).Error
}

// FindByEndpoint mengambil data subscription berdasarkan endpoint.
// Mengembalikan nil, nil jika record tidak ditemukan.
func (r *PushSubscriptionRepository) FindByEndpoint(endpoint string) (*model.PushSubscription, error) {
	var sub model.PushSubscription
	err := r.db.Where("endpoint = ?", endpoint).First(&sub).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &sub, err
}

// FindAllByUserID mengambil seluruh push subscription aktif milik user tertentu (multi-device).
func (r *PushSubscriptionRepository) FindAllByUserID(userID uint) ([]model.PushSubscription, error) {
	var subs []model.PushSubscription
	err := r.db.Where("user_id = ?", userID).Find(&subs).Error
	if err != nil {
		return nil, err
	}
	if subs == nil {
		subs = []model.PushSubscription{}
	}
	return subs, nil
}

// DeleteByEndpointAndUserID menghapus subscription berdasarkan kombinasi endpoint dan UserID.
// Menjamin user hanya dapat menghapus subscription miliknya sendiri saat unsubscribing dari browser.
func (r *PushSubscriptionRepository) DeleteByEndpointAndUserID(endpoint string, userID uint) error {
	return r.db.Where("endpoint = ? AND user_id = ?", endpoint, userID).Delete(&model.PushSubscription{}).Error
}

// DeleteByEndpoint menghapus subscription hanya berdasarkan endpoint.
// Digunakan khusus oleh internal service backend untuk membersihkan endpoint yang telah kadaluarsa / tidak valid (HTTP 404/410 dari Push Service FCM/Mozilla).
func (r *PushSubscriptionRepository) DeleteByEndpoint(endpoint string) error {
	return r.db.Where("endpoint = ?", endpoint).Delete(&model.PushSubscription{}).Error
}

// DeleteAllByUserID menghapus seluruh subscription milik user tertentu.
// Digunakan saat user logout dari semua perangkat atau saat penghapusan akun.
func (r *PushSubscriptionRepository) DeleteAllByUserID(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&model.PushSubscription{}).Error
}

// UpsertSubscription menyimpan atau memperbarui subscription secara atomic menggunakan PostgreSQL ON CONFLICT DO UPDATE.
// Jika endpoint sudah ada (baik milik user yang sama maupun user lain), kepemilikan dan kunci diperbarui secara atomic tanpa race condition.
func (r *PushSubscriptionRepository) UpsertSubscription(sub *model.PushSubscription) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"user_id",
			"p256dh",
			"auth",
			"user_agent",
			"updated_at",
		}),
	}).Create(sub).Error
}
