package repository

import (
	"errors"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type CompanyProjectRepository struct {
	db *gorm.DB
}

func NewCompanyProjectRepository(db *gorm.DB) *CompanyProjectRepository {
	return &CompanyProjectRepository{db: db}
}

// Create menyimpan data pengajuan proyek baru
func (r *CompanyProjectRepository) Create(project *model.CompanyProject) error {
	return r.db.Create(project).Error
}

// FindAllByUserID mengambil semua pengajuan proyek milik user tertentu, diurutkan terbaru
func (r *CompanyProjectRepository) FindAllByUserID(userID uint) ([]model.CompanyProject, error) {
	var list []model.CompanyProject
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&list).Error
	return list, err
}

// FindByIDAndUserID mencari proyek berdasarkan ID dan kepemilikan user_id
func (r *CompanyProjectRepository) FindByIDAndUserID(id uint, userID uint) (*model.CompanyProject, error) {
	var project model.CompanyProject
	err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&project).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &project, err
}

// Update menyimpan pembaruan model proyek
func (r *CompanyProjectRepository) Update(project *model.CompanyProject) error {
	return r.db.Save(project).Error
}

// SubmitStatus mengubah status dari draft ke pending secara kondisional
func (r *CompanyProjectRepository) SubmitStatus(id uint, userID uint) (*model.CompanyProject, error) {
	result := r.db.Model(&model.CompanyProject{}).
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

// Delete menghapus pengajuan proyek berdasarkan ID dan user_id
func (r *CompanyProjectRepository) Delete(id uint, userID uint) error {
	result := r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CompanyProject{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
