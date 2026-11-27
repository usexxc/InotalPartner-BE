package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

var (
	ErrAboutEmpoweringNotFound = errors.New("pengaturan memberdayakan bisnis tidak ditemukan")
	ErrAboutEmpoweringConflict = errors.New("pengaturan memberdayakan bisnis sudah ada")
)

type AboutEmpoweringRequest struct {
	Label       string `json:"label"`
	Title       string `json:"title"`
	TitleAccent string `json:"title_accent"`
}

type AboutEmpoweringService struct {
	repo *repository.AboutEmpoweringRepository
}

func NewAboutEmpoweringService(repo *repository.AboutEmpoweringRepository) *AboutEmpoweringService {
	return &AboutEmpoweringService{repo: repo}
}

func (s *AboutEmpoweringService) Get() (*model.AboutEmpowering, error) {
	config, err := s.repo.Get()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	return config, nil
}

func (s *AboutEmpoweringService) validateInput(req AboutEmpoweringRequest) error {
	// Label: 1-60 Unicode runes, no control chars
	if err := s.validateField("label", req.Label, 1, 60); err != nil {
		return err
	}

	// Title: 2-150 Unicode runes, no control chars
	if err := s.validateField("judul utama", req.Title, 2, 150); err != nil {
		return err
	}

	// Title Accent: 0-100 Unicode runes, no control chars
	if err := s.validateField("judul aksen", req.TitleAccent, 0, 100); err != nil {
		return err
	}

	return nil
}

func (s *AboutEmpoweringService) validateField(fieldName, val string, min, max int) error {
	for _, r := range val {
		// Tolak karakter kontrol C0 (0x00-0x1F), DEL (0x7F)
		if (r >= 0 && r <= 0x1F) || r == 0x7F {
			return newValidationError(fmt.Sprintf("%s tidak boleh memuat karakter kontrol atau baris baru", fieldName))
		}
	}

	trimmed := strings.TrimSpace(val)
	length := utf8.RuneCountInString(trimmed)

	if length < min {
		if length == 0 {
			return newValidationError(fmt.Sprintf("%s wajib diisi", fieldName))
		}
		return newValidationError(fmt.Sprintf("%s minimal %d karakter", fieldName, min))
	}

	if length > max {
		return newValidationError(fmt.Sprintf("%s maksimal %d karakter", fieldName, max))
	}

	return nil
}

func (s *AboutEmpoweringService) Create(req AboutEmpoweringRequest) (*model.AboutEmpowering, error) {
	if err := s.validateInput(req); err != nil {
		return nil, err
	}

	existing, err := s.repo.Get()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if existing != nil {
		return nil, ErrAboutEmpoweringConflict
	}

	config := &model.AboutEmpowering{
		Label:       strings.TrimSpace(req.Label),
		Title:       strings.TrimSpace(req.Title),
		TitleAccent: strings.TrimSpace(req.TitleAccent),
	}

	if err := s.repo.Create(config); err != nil {
		errStr := strings.ToLower(err.Error())
		if strings.Contains(errStr, "sudah ada") || strings.Contains(errStr, "duplicate key") || strings.Contains(errStr, "unique") {
			return nil, ErrAboutEmpoweringConflict
		}
		return nil, fmt.Errorf("gagal membuat pengaturan: %w", err)
	}

	return config, nil
}

func (s *AboutEmpoweringService) Update(req AboutEmpoweringRequest) (*model.AboutEmpowering, error) {
	existing, err := s.repo.Get()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if existing == nil {
		return nil, ErrAboutEmpoweringNotFound
	}

	if err := s.validateInput(req); err != nil {
		return nil, err
	}

	existing.Label = strings.TrimSpace(req.Label)
	existing.Title = strings.TrimSpace(req.Title)
	existing.TitleAccent = strings.TrimSpace(req.TitleAccent)

	if err := s.repo.Update(existing); err != nil {
		return nil, fmt.Errorf("gagal memperbarui pengaturan: %w", err)
	}

	return existing, nil
}

func (s *AboutEmpoweringService) Delete() error {
	existing, err := s.repo.Get()
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}
	if existing == nil {
		return ErrAboutEmpoweringNotFound
	}

	if err := s.repo.Delete(existing.ID); err != nil {
		return fmt.Errorf("gagal menghapus pengaturan: %w", err)
	}

	return nil
}
