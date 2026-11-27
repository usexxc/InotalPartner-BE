package service

import (
	"fmt"
	"strings"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

type UpsertCompanyRequest struct {
	CompanyName string `json:"company_name" binding:"omitempty,max=200"`
	LogoURL     string `json:"logo_url"     binding:"omitempty"`
	Address     string `json:"address"      binding:"omitempty"`
	Email       string `json:"email"        binding:"omitempty"`
	PhoneNumber string `json:"phone_number" binding:"omitempty,max=50"`
	Website     string `json:"website"      binding:"omitempty,max=255"`
	Description string `json:"description"  binding:"omitempty"`
}

type CompanyService struct {
	companyRepo *repository.CompanyRepository
}

func NewCompanyService(companyRepo *repository.CompanyRepository) *CompanyService {
	return &CompanyService{
		companyRepo: companyRepo,
	}
}

// GetByUserID mengambil profil perusahaan milik user
func (s *CompanyService) GetByUserID(userID uint) (*model.Company, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	return company, nil
}

// UpsertByUserID membuat profil perusahaan baru jika belum ada, atau memperbarui jika sudah ada
func (s *CompanyService) UpsertByUserID(userID uint, req UpsertCompanyRequest) (*model.Company, error) {
	company, err := s.companyRepo.FindByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}

	if company == nil {
		// Buat baru
		company = &model.Company{
			UserID:      userID,
			CompanyName: strings.TrimSpace(req.CompanyName),
			LogoURL:     strings.TrimSpace(req.LogoURL),
			Address:     strings.TrimSpace(req.Address),
			Email:       strings.TrimSpace(req.Email),
			PhoneNumber: strings.TrimSpace(req.PhoneNumber),
			Website:     strings.TrimSpace(req.Website),
			Description: strings.TrimSpace(req.Description),
		}
		if err := s.companyRepo.Create(company); err != nil {
			return nil, fmt.Errorf("failed to create company profile: %w", err)
		}
		return company, nil
	}

	// Update yang sudah ada
	if req.CompanyName != "" {
		company.CompanyName = strings.TrimSpace(req.CompanyName)
	}
	company.LogoURL = strings.TrimSpace(req.LogoURL)
	company.Address = strings.TrimSpace(req.Address)
	company.Email = strings.TrimSpace(req.Email)
	company.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	company.Website = strings.TrimSpace(req.Website)
	company.Description = strings.TrimSpace(req.Description)

	if err := s.companyRepo.Update(company); err != nil {
		return nil, fmt.Errorf("failed to update company profile: %w", err)
	}

	return company, nil
}

