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
	ErrAboutCardNotFound = errors.New("kartu tidak ditemukan")
	ErrAboutCardConflict = errors.New("konflik posisi kartu")
)

var validIcons = map[string]bool{
	"lightbulb":    true,
	"award":        true,
	"headset":      true,
	"handshake":    true,
	"target":       true,
	"rocket":       true,
	"shield-check": true,
	"users":        true,
	"trending-up":  true,
	"code":         true,
	"briefcase":    true,
	"globe":        true,
}

var validPublicRoutes = map[string]bool{
	"landing":     true,
	"tentang":     true,
	"program":     true,
	"event":       true,
	"berita":      true,
	"artikel":     true,
	"partnership": true,
	"kontak":      true,
}

var (
	routePattern = regexp.MustCompile(`^/?#(.+)$`)
	slugPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

type CreateAboutCardRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	URL         string `json:"url"`
	SortOrder   int    `json:"sort_order"`
}

type UpdateAboutCardRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	URL         string `json:"url"`
	SortOrder   int    `json:"sort_order"`
}

type AboutCardService struct {
	repo *repository.AboutCardRepository
}

func NewAboutCardService(repo *repository.AboutCardRepository) *AboutCardService {
	return &AboutCardService{repo: repo}
}

func (s *AboutCardService) GetAll() ([]model.AboutCard, error) {
	cards, err := s.repo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if cards == nil {
		cards = []model.AboutCard{}
	}
	return cards, nil
}

func (s *AboutCardService) GetByID(id uint) (*model.AboutCard, error) {
	card, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrAboutCardNotFound
	}
	return card, nil
}

func (s *AboutCardService) validateCardFields(title, description, icon, rawURL string) error {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		return newValidationError("judul wajib diisi")
	}
	titleLen := utf8.RuneCountInString(trimmedTitle)
	if titleLen < 2 || titleLen > 150 {
		return newValidationError("judul harus 2–150 karakter")
	}

	trimmedDesc := strings.TrimSpace(description)
	if trimmedDesc == "" {
		return newValidationError("deskripsi wajib diisi")
	}
	descLen := utf8.RuneCountInString(trimmedDesc)
	if descLen < 10 || descLen > 2000 {
		return newValidationError("deskripsi harus 10–2000 karakter")
	}

	if !validIcons[icon] {
		return newValidationError("pilih ikon dari katalog yang tersedia")
	}

	trimmedURL := strings.TrimSpace(rawURL)
	if trimmedURL == "" {
		return newValidationError("url wajib diisi")
	}
	if utf8.RuneCountInString(trimmedURL) > 2048 {
		return newValidationError("url maksimal 2048 karakter")
	}
	if !s.isValidTargetURL(trimmedURL) {
		return newValidationError("URL harus http/https atau route publik seperti #program")
	}

	return nil
}

func (s *AboutCardService) isValidTargetURL(val string) bool {
	if strings.ContainsAny(val, " \t\r\n\\") {
		return false
	}
	for _, r := range val {
		if (r >= 0 && r < 32) || r == 127 {
			return false
		}
	}

	// Cek route internal (#route atau /#route)
	match := routePattern.FindStringSubmatch(val)
	if len(match) == 2 {
		route := match[1]
		if validPublicRoutes[route] {
			return true
		}
		if strings.HasPrefix(route, "berita/") {
			slug := strings.TrimPrefix(route, "berita/")
			if slugPattern.MatchString(slug) {
				return true
			}
		}
		return false
	}

	// Cek HTTP/HTTPS absolut
	lower := strings.ToLower(val)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}

	parsed, err := url.Parse(val)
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

func (s *AboutCardService) Create(req CreateAboutCardRequest) (*model.AboutCard, error) {
	if err := s.validateCardFields(req.Title, req.Description, req.Icon, req.URL); err != nil {
		return nil, err
	}

	card := &model.AboutCard{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Icon:        req.Icon,
		URL:         strings.TrimSpace(req.URL),
		SortOrder:   req.SortOrder,
	}

	if err := s.repo.CreateWithPosition(card); err != nil {
		if errors.Is(err, repository.ErrInvalidPosition) {
			return nil, fmt.Errorf("%w: %s", ErrAboutCardConflict, err.Error())
		}
		return nil, fmt.Errorf("gagal membuat kartu: %w", err)
	}

	return card, nil
}

func (s *AboutCardService) Update(id uint, req UpdateAboutCardRequest) (*model.AboutCard, error) {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrAboutCardNotFound
	}

	if err := s.validateCardFields(req.Title, req.Description, req.Icon, req.URL); err != nil {
		return nil, err
	}

	existing.Title = strings.TrimSpace(req.Title)
	existing.Description = strings.TrimSpace(req.Description)
	existing.Icon = req.Icon
	existing.URL = strings.TrimSpace(req.URL)
	existing.SortOrder = req.SortOrder

	if err := s.repo.UpdateWithPosition(existing); err != nil {
		if errors.Is(err, repository.ErrInvalidPosition) {
			return nil, fmt.Errorf("%w: %s", ErrAboutCardConflict, err.Error())
		}
		return nil, fmt.Errorf("gagal memperbarui kartu: %w", err)
	}

	return existing, nil
}

func (s *AboutCardService) Delete(id uint) error {
	existing, err := s.repo.FindByID(id)
	if err != nil {
		return ErrAboutCardNotFound
	}

	if err := s.repo.DeleteAndCompact(id, existing.SortOrder); err != nil {
		return fmt.Errorf("gagal menghapus kartu: %w", err)
	}

	return nil
}
