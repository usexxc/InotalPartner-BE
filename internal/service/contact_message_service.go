package service

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

var (
	ErrContactNotFound = errors.New("pesan kontak tidak ditemukan")
)

// AllowedTopics daftar topik resmi yang sesuai dengan dropdown pada formulir publik frontend.
var AllowedTopics = []string{
	"Kemitraan & Partnership",
	"Program & Kolaborasi",
	"Event & Komunitas",
	"Media & Publikasi",
	"Lainnya",
}

// ─── DTOs ─────────────────────────────────────────────────────────────────────

type SubmitContactRequest struct {
	Name       string `json:"name"`
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Profession string `json:"profession"`
	Topic      string `json:"topic"`
	Subject    string `json:"subject"`
	Message    string `json:"message"`
}

type MarkContactReadRequest struct {
	IsRead *bool `json:"is_read"`
}

// ContactMessageResponse representasi data pesan yang dikembalikan ke frontend.
// Menyediakan alias name (untuk FullName) dan subject (untuk Topic) agar 100% kompatibel dengan frontend.
type ContactMessageResponse struct {
	ID         uint       `json:"id"`
	FullName   string     `json:"full_name"`
	Name       string     `json:"name"`
	Email      string     `json:"email"`
	Profession string     `json:"profession"`
	Topic      string     `json:"topic"`
	Subject    string     `json:"subject"`
	Message    string     `json:"message"`
	Status     string     `json:"status"` // "unread" | "read"
	ReadAt     *time.Time `json:"read_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func FormatContactMessage(msg model.ContactMessage) ContactMessageResponse {
	status := "unread"
	if msg.ReadAt != nil {
		status = "read"
	}
	return ContactMessageResponse{
		ID:         msg.ID,
		FullName:   msg.FullName,
		Name:       msg.FullName,
		Email:      msg.Email,
		Profession: msg.Profession,
		Topic:      msg.Topic,
		Subject:    msg.Topic,
		Message:    msg.Message,
		Status:     status,
		ReadAt:     msg.ReadAt,
		CreatedAt:  msg.CreatedAt,
		UpdatedAt:  msg.UpdatedAt,
	}
}

func FormatContactMessages(list []model.ContactMessage) []ContactMessageResponse {
	res := make([]ContactMessageResponse, len(list))
	for i, m := range list {
		res[i] = FormatContactMessage(m)
	}
	return res
}

// ─── Service ──────────────────────────────────────────────────────────────────

type ContactMessageService struct {
	repo *repository.ContactMessageRepository
}

func NewContactMessageService(repo *repository.ContactMessageRepository) *ContactMessageService {
	return &ContactMessageService{repo: repo}
}

// SubmitMessage memvalidasi dan menyimpan pesan kontak publik.
func (s *ContactMessageService) SubmitMessage(req SubmitContactRequest) (*ContactMessageResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		fullName = strings.TrimSpace(req.Name)
	}
	if fullName == "" {
		return nil, newValidationError("nama lengkap wajib diisi")
	}
	if utf8.RuneCountInString(fullName) < 2 {
		return nil, newValidationError("nama lengkap minimal 2 karakter")
	}
	if utf8.RuneCountInString(fullName) > 150 {
		return nil, newValidationError("nama lengkap maksimal 150 karakter")
	}

	email := strings.TrimSpace(req.Email)
	if email == "" {
		return nil, newValidationError("email wajib diisi")
	}
	if utf8.RuneCountInString(email) > 255 {
		return nil, newValidationError("email maksimal 255 karakter")
	}
	parsedAddr, err := mail.ParseAddress(email)
	if err != nil || parsedAddr.Address != email {
		return nil, newValidationError("format email tidak valid")
	}

	profession := strings.TrimSpace(req.Profession)
	if profession == "" {
		return nil, newValidationError("profesi wajib diisi")
	}
	if utf8.RuneCountInString(profession) > 100 {
		return nil, newValidationError("profesi maksimal 100 karakter")
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		topic = strings.TrimSpace(req.Subject)
	}
	if topic == "" {
		return nil, newValidationError("topik wajib dipilih")
	}
	if !s.isAllowedTopic(topic) {
		return nil, newValidationError("topik yang dipilih tidak valid")
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		return nil, newValidationError("pesan wajib diisi")
	}
	if utf8.RuneCountInString(message) < 10 {
		return nil, newValidationError("pesan minimal 10 karakter")
	}
	if utf8.RuneCountInString(message) > 5000 {
		return nil, newValidationError("pesan maksimal 5000 karakter")
	}

	msg := &model.ContactMessage{
		FullName:   fullName,
		Email:      email,
		Profession: profession,
		Topic:      topic,
		Message:    message,
		ReadAt:     nil,
	}

	if err := s.repo.Create(msg); err != nil {
		return nil, fmt.Errorf("gagal menyimpan pesan kontak: %w", err)
	}

	res := FormatContactMessage(*msg)
	return &res, nil
}

func (s *ContactMessageService) isAllowedTopic(val string) bool {
	for _, t := range AllowedTopics {
		if strings.EqualFold(t, val) {
			return true
		}
	}
	return false
}

// GetAll mengambil pesan kontak dengan pagination, filter status, dan statistik.
func (s *ContactMessageService) GetAll(filter repository.ContactMessageFilter) ([]ContactMessageResponse, int64, repository.ContactMessageStats, error) {
	list, total, err := s.repo.FindAll(filter)
	if err != nil {
		return nil, 0, repository.ContactMessageStats{}, fmt.Errorf("database error: %w", err)
	}

	stats, err := s.repo.GetStats()
	if err != nil {
		return nil, 0, repository.ContactMessageStats{}, fmt.Errorf("database error: %w", err)
	}

	return FormatContactMessages(list), total, stats, nil
}

// GetByID mengambil detail pesan kontak berdasarkan ID.
func (s *ContactMessageService) GetByID(id uint) (*ContactMessageResponse, error) {
	if id == 0 {
		return nil, newValidationError("ID tidak valid")
	}

	msg, err := s.repo.FindByID(id)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if msg == nil {
		return nil, ErrContactNotFound
	}

	res := FormatContactMessage(*msg)
	return &res, nil
}

// SetReadStatus menandai status dibaca/belum dibaca pada pesan kontak.
func (s *ContactMessageService) SetReadStatus(id uint, isRead bool) (*ContactMessageResponse, error) {
	if id == 0 {
		return nil, newValidationError("ID tidak valid")
	}

	msg, err := s.repo.UpdateReadStatus(id, isRead)
	if err != nil {
		return nil, fmt.Errorf("database error: %w", err)
	}
	if msg == nil {
		return nil, ErrContactNotFound
	}

	res := FormatContactMessage(*msg)
	return &res, nil
}

// Delete menghapus pesan kontak berdasarkan ID.
func (s *ContactMessageService) Delete(id uint) error {
	if id == 0 {
		return newValidationError("ID tidak valid")
	}

	msg, err := s.repo.FindByID(id)
	if err != nil {
		return fmt.Errorf("database error: %w", err)
	}
	if msg == nil {
		return ErrContactNotFound
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("gagal menghapus pesan kontak: %w", err)
	}
	return nil
}
