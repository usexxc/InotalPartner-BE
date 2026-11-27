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

// CompanyActivity menggabungkan profil perusahaan dengan jumlah pengajuan yang
// benar-benar disubmit (status selain draft). Dipakai kartu "Collaborating
// Companies" di dashboard agar angkanya berasal dari data nyata, bukan contoh.
type CompanyActivity struct {
	Company            model.Company
	ProjectCount       int64
	CollaborationCount int64
}

// ListWithActivity mengambil seluruh profil perusahaan beserta jumlah proyek dan
// kolaborasi non-draft milik masing-masing akun.
func (r *CompanyRepository) ListWithActivity() ([]CompanyActivity, error) {
	var companies []model.Company
	if err := r.db.Order("company_name ASC, id ASC").Find(&companies).Error; err != nil {
		return nil, err
	}

	type countRow struct {
		UserID uint
		Total  int64
	}
	totals := func(model any) (map[uint]int64, error) {
		var rows []countRow
		if err := r.db.Model(model).
			Select("user_id, COUNT(*) AS total").
			Where("status <> ?", "draft").
			Group("user_id").
			Scan(&rows).Error; err != nil {
			return nil, err
		}
		out := make(map[uint]int64, len(rows))
		for _, row := range rows {
			out[row.UserID] = row.Total
		}
		return out, nil
	}

	projects, err := totals(&model.CompanyProject{})
	if err != nil {
		return nil, err
	}
	collaborations, err := totals(&model.CompanyCollaboration{})
	if err != nil {
		return nil, err
	}

	activity := make([]CompanyActivity, 0, len(companies))
	for _, company := range companies {
		activity = append(activity, CompanyActivity{
			Company:            company,
			ProjectCount:       projects[company.UserID],
			CollaborationCount: collaborations[company.UserID],
		})
	}
	return activity, nil
}
