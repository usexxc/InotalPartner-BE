package repository

import (
	"errors"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

type CompanyRepository struct {
	db *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{db: db}
}

// FindByUserID mencari company berdasarkan UserID
func (r *CompanyRepository) FindByUserID(userID uint) (*model.Company, error) {
	var company model.Company
	err := r.db.Where("user_id = ?", userID).First(&company).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &company, err
}

// Create menyimpan company baru ke database
func (r *CompanyRepository) Create(company *model.Company) error {
	return r.db.Create(company).Error
}

// Update memperbarui data company yang sudah ada
func (r *CompanyRepository) Update(company *model.Company) error {
	return r.db.Save(company).Error
}

