package repository

import (
	"errors"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type PartnerRepository struct {
	db *gorm.DB
}

func NewPartnerRepository(db *gorm.DB) *PartnerRepository {
	return &PartnerRepository{db: db}
}

// FindAll mengambil seluruh mitra untuk dashboard admin (termasuk nonaktif).
func (r *PartnerRepository) FindAll() ([]model.Partner, error) {
	var partners []model.Partner
	err := r.db.
		Order("sort_order ASC, id ASC").
		Find(&partners).Error
	if err != nil {
		return nil, err
	}
	if partners == nil {
		partners = []model.Partner{}
	}
	return partners, nil
}

// FindAllActive mengambil mitra aktif saja untuk halaman publik.
func (r *PartnerRepository) FindAllActive() ([]model.Partner, error) {
	var partners []model.Partner
	err := r.db.
		Where("is_active = ?", true).
		Order("sort_order ASC, id ASC").
		Find(&partners).Error
	if err != nil {
		return nil, err
	}
	if partners == nil {
		partners = []model.Partner{}
	}
	return partners, nil
}

// FindByID mengambil mitra berdasarkan ID.
func (r *PartnerRepository) FindByID(id uint) (*model.Partner, error) {
	var partner model.Partner
	err := r.db.First(&partner, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("mitra tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &partner, nil
}

// Create menyimpan mitra baru.
func (r *PartnerRepository) Create(partner *model.Partner) error {
	return r.db.Create(partner).Error
}

// Update memperbarui data mitra.
func (r *PartnerRepository) Update(partner *model.Partner) error {
	return r.db.Save(partner).Error
}

// Delete menghapus mitra berdasarkan ID.
func (r *PartnerRepository) Delete(id uint) error {
	return r.db.Delete(&model.Partner{}, id).Error
}
