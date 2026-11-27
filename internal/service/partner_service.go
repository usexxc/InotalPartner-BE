package service

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

var (
	ErrPartnerNotFound = errors.New("mitra tidak ditemukan")
)

var (
	safeUploadLogoRegex = regexp.MustCompile(`^/uploads/[A-Za-z0-9_-][A-Za-z0-9._-]*$`)
)

type CreatePartnerRequest struct {
	Name       string `json:"name"`
	LogoURL    string `json:"logo_url"`
	WebsiteURL string `json:"website_url"`
	SortOrder  int    `json:"sort_order"`
	IsActive   *bool  `json:"is_active"`
}

type UpdatePartnerRequest struct {
	Name       string `json:"name"`
	LogoURL    string `json:"logo_url"`
	WebsiteURL string `json:"website_url"`
	SortOrder  int    `json:"sort_order"`
	IsActive   *bool  `json:"is_active"`
}

type PartnerService struct {
	repo *repository.PartnerRepository
}

func NewPartnerService(repo *repository.PartnerRepository) *PartnerService {
	return &PartnerService{repo: repo}
}

func (s *PartnerService) GetAll() ([]model.Partner, error) {
	partners, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if partners == nil {
		partners = []model.Partner{}
	}
	return partners, nil
}

func (s *PartnerService) GetAllActive() ([]model.Partner, error) {
	partners, err := s.repo.FindAllActive()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if partners == nil {
		partners = []model.Partner{}
	}
	return partners, nil
}

func (s *PartnerService) GetByID(id uint) (*model.Partner, error) {
	partner, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrPartnerNotFound
	}
	return partner, nil
}

func (s *PartnerService) validatePartnerInput(name, logoURL, websiteURL string, sortOrder int, isActive *bool) error {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return newValidationError("nama mitra wajib diisi")
	}
	nameLength := utf8.RuneCountInString(trimmedName)
	if nameLength < 2 || nameLength > 150 {
		return newValidationError("nama mitra harus 2–150 karakter")
	}

	trimmedLogo := strings.TrimSpace(logoURL)
	if trimmedLogo != "" {
		if !s.isValidLogoURL(trimmedLogo) {
			return newValidationError("logo harus berupa URL http/https atau path /uploads/ yang valid")
		}
	}

	trimmedWebsite := strings.TrimSpace(websiteURL)
	if trimmedWebsite != "" {
		if !s.isValidWebsiteURL(trimmedWebsite) {
			return newValidationError("tautan situs harus berupa URL http atau https yang valid")
		}
	}

	if sortOrder < 0 {
		return newValidationError("urutan tampil harus bilangan bulat nol atau lebih")
	}

	if isActive == nil {
		return newValidationError("status aktif wajib diisi")
	}

	return nil
}

func (s *PartnerService) isValidLogoURL(raw string) bool {
	if safeUploadLogoRegex.MatchString(raw) {
		return true
	}
	return s.isValidWebsiteURL(raw)
}

func (s *PartnerService) isValidWebsiteURL(raw string) bool {
	if strings.ContainsAny(raw, " \t\r\n\\") {
		return false
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") || strings.HasPrefix(lower, "file:") {
		return false
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	if parsed.Hostname() == "" {
		return false
	}
	if parsed.User != nil {
		return false
	}
	return true
}

func (s *PartnerService) Create(req CreatePartnerRequest) (*model.Partner, error) {
	if err := s.validatePartnerInput(req.Name, req.LogoURL, req.WebsiteURL, req.SortOrder, req.IsActive); err != nil {
		return nil, err
	}

	partner := &model.Partner{
		Name:       strings.TrimSpace(req.Name),
		LogoURL:    strings.TrimSpace(req.LogoURL),
		WebsiteURL: strings.TrimSpace(req.WebsiteURL),
		SortOrder:  req.SortOrder,
		IsActive:   *req.IsActive,
	}

	if err := s.repo.Create(partner); err != nil {
		return nil, fmt.Errorf("gagal membuat mitra: %w", err)
	}

	return partner, nil
}

func (s *PartnerService) Update(id uint, req UpdatePartnerRequest) (*model.Partner, error) {
	partner, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrPartnerNotFound
	}

	if err := s.validatePartnerInput(req.Name, req.LogoURL, req.WebsiteURL, req.SortOrder, req.IsActive); err != nil {
		return nil, err
	}

	partner.Name = strings.TrimSpace(req.Name)
	partner.LogoURL = strings.TrimSpace(req.LogoURL)
	partner.WebsiteURL = strings.TrimSpace(req.WebsiteURL)
	partner.SortOrder = req.SortOrder
	partner.IsActive = *req.IsActive

	if err := s.repo.Update(partner); err != nil {
		return nil, fmt.Errorf("gagal memperbarui mitra: %w", err)
	}

	return partner, nil
}

func (s *PartnerService) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return ErrPartnerNotFound
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("gagal menghapus mitra: %w", err)
	}

	return nil
}
