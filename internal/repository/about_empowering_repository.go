package repository

import (
	"errors"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type AboutEmpoweringRepository struct {
	db *gorm.DB
}

func NewAboutEmpoweringRepository(db *gorm.DB) *AboutEmpoweringRepository {
	return &AboutEmpoweringRepository{db: db}
}

// Get mengambil konfigurasi singleton. Mengembalikan nil, nil jika belum ada.
func (r *AboutEmpoweringRepository) Get() (*model.AboutEmpowering, error) {
	var config model.AboutEmpowering
	err := r.db.First(&config).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// Create membuat konfigurasi baru. Gunakan transaksi untuk mencegah duplikat singleton.
func (r *AboutEmpoweringRepository) Create(config *model.AboutEmpowering) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Kunci tabel secara eksklusif dalam transaksi untuk mencegah race condition
		if err := tx.Exec("LOCK TABLE about_empowerings IN EXCLUSIVE MODE").Error; err != nil {
			return err
		}

		var count int64
		if err := tx.Model(&model.AboutEmpowering{}).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("konfigurasi sudah ada")
		}
		if config.SingletonKey == "" {
			config.SingletonKey = "default"
		}
		return tx.Create(config).Error
	})
}

// Update memperbarui konfigurasi yang sudah ada.
func (r *AboutEmpoweringRepository) Update(config *model.AboutEmpowering) error {
	return r.db.Save(config).Error
}

// Delete menghapus konfigurasi berdasarkan ID.
func (r *AboutEmpoweringRepository) Delete(id uint) error {
	return r.db.Delete(&model.AboutEmpowering{}, id).Error
}
