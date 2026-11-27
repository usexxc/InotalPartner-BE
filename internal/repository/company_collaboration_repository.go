package repository

import (
	"errors"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type CompanyCollaborationRepository struct {
	db *gorm.DB
}

func NewCompanyCollaborationRepository(db *gorm.DB) *CompanyCollaborationRepository {
	return &CompanyCollaborationRepository{db: db}
}

// Create menyimpan data pengajuan kolaborasi baru
func (r *CompanyCollaborationRepository) Create(collab *model.CompanyCollaboration) error {
	return r.db.Create(collab).Error
}

// FindAllByUserID mengambil semua pengajuan kolaborasi milik user tertentu, diurutkan terbaru
func (r *CompanyCollaborationRepository) FindAllByUserID(userID uint) ([]model.CompanyCollaboration, error) {
	var list []model.CompanyCollaboration
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&list).Error
	return list, err
}

// FindByIDAndUserID mencari kolaborasi berdasarkan ID dan kepemilikan user_id
func (r *CompanyCollaborationRepository) FindByIDAndUserID(id uint, userID uint) (*model.CompanyCollaboration, error) {
	var collab model.CompanyCollaboration
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&collab).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &collab, err
}

// Update menyimpan pembaruan model kolaborasi
func (r *CompanyCollaborationRepository) Update(collab *model.CompanyCollaboration) error {
	return r.db.Save(collab).Error
}

// SubmitStatus mengubah status dari draft ke pending secara kondisional
func (r *CompanyCollaborationRepository) SubmitStatus(id uint, userID uint) (*model.CompanyCollaboration, error) {
	result := r.db.Model(&model.CompanyCollaboration{}).
		Where("id = ? AND user_id = ? AND status = ?", id, userID, "draft").
		Update("status", "pending")
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return r.FindByIDAndUserID(id, userID)
}

// Delete menghapus pengajuan kolaborasi berdasarkan ID dan user_id
func (r *CompanyCollaborationRepository) Delete(id uint, userID uint) error {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CompanyCollaboration{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
