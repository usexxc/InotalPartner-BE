package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type NotificationRepository struct {
	db *gorm.DB
}

func NewNotificationRepository(db *gorm.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

// Create menyimpan satu notifikasi baru ke database.
// Menggunakan SavePoint jika db sedang berada dalam transaksi aktif, sehingga bila terjadi unique constraint violation
// transaksi induk tidak masuk ke status aborted dan query verifikasi ulang tetap dapat berjalan dengan aman.
func (r *NotificationRepository) Create(notification *model.Notification) error {
	return r.db.SavePoint("sp_create_notification").Create(notification).Error
}

// RollbackToSavePoint membatalkan perubahan ke savepoint saat terjadi error pada operasi Create dalam transaksi.
func (r *NotificationRepository) RollbackToSavePoint() {
	r.db.RollbackTo("sp_create_notification")
}

// FindByID mencari satu notifikasi berdasarkan ID dengan batasan kepemilikan UserID.
// Mengembalikan nil, nil jika record tidak ditemukan.
func (r *NotificationRepository) FindByID(id uint, userID uint) (*model.Notification, error) {
	var notif model.Notification
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&notif).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &notif, err
}

// FindAllByUserID mengambil daftar notifikasi milik user tertentu dengan pagination dan opsi filter unread_only.
// Hasil selalu diurutkan dari created_at terbaru (DESC).
// Otomatis mengabaikan data yang sudah di-soft delete oleh GORM.
func (r *NotificationRepository) FindAllByUserID(userID uint, page, limit int, unreadOnly bool) ([]model.Notification, int64, error) {
	var notifications []model.Notification
	var total int64

	query := r.db.Model(&model.Notification{}).Where("user_id = ?", userID)
	if unreadOnly {
		query = query.Where("read_at IS NULL")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	err := query.
		Order("created_at DESC, id DESC").
		Offset(offset).
		Limit(limit).
		Find(&notifications).Error
	if err != nil {
		return nil, 0, err
	}

	if notifications == nil {
		notifications = []model.Notification{}
	}

	return notifications, total, nil
}

// CountUnreadByUserID menghitung jumlah notifikasi aktif milik user yang belum dibaca (read_at IS NULL).
func (r *NotificationRepository) CountUnreadByUserID(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&count).Error
	return count, err
}

// MarkAsRead menandai satu notifikasi milik user sebagai dibaca pada waktu readAt.
// Menggunakan klausa WHERE read_at IS NULL agar tidak menimpa timestamp baca jika sudah dibaca sebelumnya.
func (r *NotificationRepository) MarkAsRead(id uint, userID uint, readAt time.Time) error {
	result := r.db.Model(&model.Notification{}).
		Where("id = ? AND user_id = ? AND read_at IS NULL", id, userID).
		Update("read_at", readAt)
	return result.Error
}

// MarkAllAsRead menandai seluruh notifikasi aktif yang belum dibaca milik user tertentu menjadi dibaca.
// Menggunakan timestamp readAt yang seragam untuk seluruh baris yang diperbarui.
func (r *NotificationRepository) MarkAllAsRead(userID uint, readAt time.Time) error {
	result := r.db.Model(&model.Notification{}).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", readAt)
	return result.Error
}

// FindByIdempotencyKey mencari notifikasi aktif berdasarkan kombinasi UserID dan IdempotencyKey.
// Wajib menyertakan UserID agar pencarian terikat pada kepemilikan user.
func (r *NotificationRepository) FindByIdempotencyKey(userID uint, idempotencyKey string) (*model.Notification, error) {
	var notif model.Notification
	err := r.db.Where("user_id = ? AND idempotency_key = ?", userID, idempotencyKey).First(&notif).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &notif, err
}

// FindByIdempotencyKeyUnscoped mencari notifikasi berdasarkan UserID dan IdempotencyKey termasuk data yang sudah di-soft delete (Unscoped).
// Digunakan dalam penanganan idempotency policy dan deteksi race condition constraint database.
func (r *NotificationRepository) FindByIdempotencyKeyUnscoped(userID uint, idempotencyKey string) (*model.Notification, error) {
	var notif model.Notification
	err := r.db.Unscoped().Where("user_id = ? AND idempotency_key = ?", userID, idempotencyKey).First(&notif).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &notif, err
}
