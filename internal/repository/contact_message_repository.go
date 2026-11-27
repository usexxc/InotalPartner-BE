package repository

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type ContactMessageFilter struct {
	Search string // nama, email, profesi, topic, message
	Status string // "all", "read", "unread"
	Page   int
	Limit  int
}

type ContactMessageStats struct {
	Total  int64 `json:"total"`
	Unread int64 `json:"unread"`
	Read   int64 `json:"read"`
}

type ContactMessageRepository struct {
	db *gorm.DB
}

func NewContactMessageRepository(db *gorm.DB) *ContactMessageRepository {
	return &ContactMessageRepository{db: db}
}

// Create menyimpan pesan kontak baru.
func (r *ContactMessageRepository) Create(msg *model.ContactMessage) error {
	return r.db.Create(msg).Error
}

// FindByID mencari pesan kontak berdasarkan ID.
func (r *ContactMessageRepository) FindByID(id uint) (*model.ContactMessage, error) {
	var msg model.ContactMessage
	err := r.db.First(&msg, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &msg, err
}

// FindAll mengambil daftar pesan kontak dengan pagination, filter status, pencarian, dan terurut created_at DESC.
func (r *ContactMessageRepository) FindAll(filter ContactMessageFilter) ([]model.ContactMessage, int64, error) {
	query := r.db.Model(&model.ContactMessage{})

	switch filter.Status {
	case "read":
		query = query.Where("read_at IS NOT NULL")
	case "unread":
		query = query.Where("read_at IS NULL")
	}

	search := strings.TrimSpace(filter.Search)
	if search != "" {
		keyword := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(full_name) LIKE ? OR LOWER(email) LIKE ? OR LOWER(profession) LIKE ? OR LOWER(topic) LIKE ? OR LOWER(message) LIKE ?",
			keyword, keyword, keyword, keyword, keyword,
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 10
	} else if limit > 100 {
		limit = 100
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	var list []model.ContactMessage
	err := query.Order("created_at DESC, id DESC").Limit(limit).Offset(offset).Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// GetStats menghitung total pesan, pesan yang belum dibaca, dan pesan yang sudah dibaca.
func (r *ContactMessageRepository) GetStats() (ContactMessageStats, error) {
	var stats ContactMessageStats

	if err := r.db.Model(&model.ContactMessage{}).Count(&stats.Total).Error; err != nil {
		return stats, err
	}

	if err := r.db.Model(&model.ContactMessage{}).Where("read_at IS NULL").Count(&stats.Unread).Error; err != nil {
		return stats, err
	}

	stats.Read = stats.Total - stats.Unread
	return stats, nil
}

// Update menyimpan perubahan pesan kontak.
func (r *ContactMessageRepository) Update(msg *model.ContactMessage) error {
	return r.db.Save(msg).Error
}

// UpdateReadStatus memperbarui read_at secara langsung pada kolom database.
func (r *ContactMessageRepository) UpdateReadStatus(id uint, isRead bool) (*model.ContactMessage, error) {
	var msg model.ContactMessage
	err := r.db.First(&msg, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	if isRead {
		now := r.db.NowFunc()
		msg.ReadAt = &now
		if err := r.db.Model(&msg).Update("read_at", now).Error; err != nil {
			return nil, err
		}
	} else {
		msg.ReadAt = nil
		if err := r.db.Model(&msg).Select("read_at").Updates(map[string]interface{}{"read_at": nil}).Error; err != nil {
			return nil, err
		}
	}

	return &msg, nil
}

// Delete melakukan soft delete pesan kontak.
func (r *ContactMessageRepository) Delete(id uint) error {
	return r.db.Delete(&model.ContactMessage{}, id).Error
}
