package service

import (
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

var allowedCollaborationCategories = map[string]bool{
	"Teknologi":              true,
	"Pemasaran":              true,
	"Riset dan pengembangan": true,
	"Pelatihan":              true,
	"Lainnya":                true,
}

var allowedCollaborationBenefits = map[string]bool{
	"Bagi hasil":              true,
	"Biaya layanan":           true,
	"Pertukaran sumber daya":  true,
	"Kesepakatan bersama":     true,
}

type CollaborationRequest struct {
	Title        string `json:"title"`
	Company      string `json:"company"`
	Location     string `json:"location"`
	ContactEmail string `json:"contact_email"`
	Category     string `json:"category"`
	Partner      string `json:"partner"`
	Budget       *int64 `json:"budget"`
	Benefit      string `json:"benefit"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
}

type CompanyCollaborationService struct {
	repo         *repository.CompanyCollaborationRepository
	notifSvc     *NotificationService
	userRepo     *repository.UserRepository
}

func NewCompanyCollaborationService(
	repo *repository.CompanyCollaborationRepository,
	notifSvc *NotificationService,
	userRepo *repository.UserRepository,
) *CompanyCollaborationService {
	return &CompanyCollaborationService{
		repo:     repo,
		notifSvc: notifSvc,
		userRepo: userRepo,
	}
}

func (s *CompanyCollaborationService) validate(req *CollaborationRequest) error {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return &ValidationError{Message: "Judul kolaborasi wajib diisi"}
	}
	if len(req.Title) > 150 {
		return &ValidationError{Message: "Judul kolaborasi maksimal 150 karakter"}
	}

	req.Company = strings.TrimSpace(req.Company)
	if req.Company == "" {
		return &ValidationError{Message: "Nama perusahaan wajib diisi"}
	}
	if len(req.Company) > 150 {
		return &ValidationError{Message: "Nama perusahaan maksimal 150 karakter"}
	}

	req.Location = strings.TrimSpace(req.Location)
	if req.Location == "" {
		return &ValidationError{Message: "Lokasi wajib diisi"}
	}
	if len(req.Location) > 150 {
		return &ValidationError{Message: "Lokasi maksimal 150 karakter"}
	}

	req.ContactEmail = strings.TrimSpace(req.ContactEmail)
	if req.ContactEmail == "" {
		return &ValidationError{Message: "Email narahubung wajib diisi"}
	}
	if len(req.ContactEmail) > 254 {
		return &ValidationError{Message: "Email narahubung maksimal 254 karakter"}
	}
	if _, err := mail.ParseAddress(req.ContactEmail); err != nil {
		return &ValidationError{Message: "Format email narahubung tidak valid"}
	}

	req.Category = strings.TrimSpace(req.Category)
	if req.Category == "" {
		return &ValidationError{Message: "Kategori wajib dipilih"}
	}
	if !allowedCollaborationCategories[req.Category] {
		return &ValidationError{Message: "Pilihan kategori tidak valid"}
	}

	req.Partner = strings.TrimSpace(req.Partner)
	if req.Partner == "" {
		return &ValidationError{Message: "Mitra yang dicari wajib diisi"}
	}
	if len(req.Partner) > 150 {
		return &ValidationError{Message: "Mitra yang dicari maksimal 150 karakter"}
	}

	if req.Budget != nil && *req.Budget < 0 {
		return &ValidationError{Message: "Anggaran kerja sama tidak boleh bernilai negatif"}
	}

	req.Benefit = strings.TrimSpace(req.Benefit)
	if req.Benefit == "" {
		return &ValidationError{Message: "Model manfaat wajib dipilih"}
	}
	if !allowedCollaborationBenefits[req.Benefit] {
		return &ValidationError{Message: "Pilihan model manfaat tidak valid"}
	}

	req.StartDate = strings.TrimSpace(req.StartDate)
	if req.StartDate == "" {
		return &ValidationError{Message: "Tanggal mulai wajib diisi"}
	}
	parsedStart, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return &ValidationError{Message: "Format tanggal mulai harus YYYY-MM-DD"}
	}

	req.EndDate = strings.TrimSpace(req.EndDate)
	if req.EndDate == "" {
		return &ValidationError{Message: "Tanggal selesai wajib diisi"}
	}
	parsedEnd, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return &ValidationError{Message: "Format tanggal selesai harus YYYY-MM-DD"}
	}

	if parsedEnd.Before(parsedStart) {
		return &ValidationError{Message: "Tanggal selesai tidak boleh lebih awal daripada tanggal mulai"}
	}

	req.Description = strings.TrimSpace(req.Description)
	if req.Description == "" {
		return &ValidationError{Message: "Deskripsi ruang lingkup kolaborasi wajib diisi"}
	}
	if len(req.Description) > 5000 {
		return &ValidationError{Message: "Deskripsi ruang lingkup maksimal 5.000 karakter"}
	}

	req.Requirements = strings.TrimSpace(req.Requirements)
	if req.Requirements == "" {
		return &ValidationError{Message: "Persyaratan dan kontribusi wajib diisi"}
	}
	if len(req.Requirements) > 3000 {
		return &ValidationError{Message: "Persyaratan dan kontribusi maksimal 3.000 karakter"}
	}

	return nil
}

// Create membuat draf pengajuan kolaborasi baru
func (s *CompanyCollaborationService) Create(userID uint, req CollaborationRequest) (*model.CompanyCollaboration, error) {
	if err := s.validate(&req); err != nil {
		return nil, err
	}

	var budget int64
	if req.Budget != nil {
		budget = *req.Budget
	}

	collab := &model.CompanyCollaboration{
		UserID:       userID,
		Title:        req.Title,
		Company:      req.Company,
		Location:     req.Location,
		ContactEmail: req.ContactEmail,
		Category:     req.Category,
		Partner:      req.Partner,
		Budget:       budget,
		Benefit:      req.Benefit,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
		Description:  req.Description,
		Requirements: req.Requirements,
		Status:       "draft",
	}

	if err := s.repo.Create(collab); err != nil {
		return nil, err
	}

	return collab, nil
}

// GetAllByUserID mengambil seluruh daftar kolaborasi milik user
func (s *CompanyCollaborationService) GetAllByUserID(userID uint) ([]model.CompanyCollaboration, error) {
	return s.repo.FindAllByUserID(userID)
}

// GetByIDAndUserID mengambil detail satu kolaborasi milik user
func (s *CompanyCollaborationService) GetByIDAndUserID(id uint, userID uint) (*model.CompanyCollaboration, error) {
	collab, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if collab == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return collab, nil
}

// Update memperbarui draf kolaborasi milik user
func (s *CompanyCollaborationService) Update(id uint, userID uint, req CollaborationRequest) (*model.CompanyCollaboration, error) {
	collab, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if collab == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if collab.Status != "draft" {
		return nil, &ValidationError{Message: "Pengajuan yang sudah dikirim atau sedang diproses tidak dapat diubah"}
	}

	if err := s.validate(&req); err != nil {
		return nil, err
	}

	var budget int64
	if req.Budget != nil {
		budget = *req.Budget
	}

	collab.Title = req.Title
	collab.Company = req.Company
	collab.Location = req.Location
	collab.ContactEmail = req.ContactEmail
	collab.Category = req.Category
	collab.Partner = req.Partner
	collab.Budget = budget
	collab.Benefit = req.Benefit
	collab.StartDate = req.StartDate
	collab.EndDate = req.EndDate
	collab.Description = req.Description
	collab.Requirements = req.Requirements

	if err := s.repo.Update(collab); err != nil {
		return nil, err
	}

	return collab, nil
}

// Submit mengajukan kolaborasi dari status draft ke pending
func (s *CompanyCollaborationService) Submit(id uint, userID uint) (*model.CompanyCollaboration, error) {
	collab, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if collab == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if collab.Status != "draft" {
		return nil, &ValidationError{Message: "Pengajuan sudah dikirim dan sedang menunggu pemeriksaan"}
	}

	// Validasi ulang data yang ada sebelum submit
	currentReq := CollaborationRequest{
		Title:        collab.Title,
		Company:      collab.Company,
		Location:     collab.Location,
		ContactEmail: collab.ContactEmail,
		Category:     collab.Category,
		Partner:      collab.Partner,
		Budget:       &collab.Budget,
		Benefit:      collab.Benefit,
		StartDate:    collab.StartDate,
		EndDate:      collab.EndDate,
		Description:  collab.Description,
		Requirements: collab.Requirements,
	}
	if err := s.validate(&currentReq); err != nil {
		return nil, err
	}

	updated, err := s.repo.SubmitStatus(id, userID)
	if err != nil {
		return nil, err
	}
	if updated == nil {
		return nil, &ValidationError{Message: "Pengajuan gagal dikirim atau status sudah berubah"}
	}

	// Buat notifikasi untuk seluruh Admin dan Super Admin jika notifSvc dan userRepo tersedia
	if s.notifSvc != nil && s.userRepo != nil {
		admins, adminErr := s.userRepo.FindUsersByRoleNames([]string{"admin", "super_admin"})
		if adminErr != nil {
			log.Printf("[notification] Warning: Gagal mencari admin penerima notifikasi kolaborasi: %v", adminErr)
		} else {
			companyName := strings.TrimSpace(updated.Company)
			if companyName == "" {
				companyName = "Company"
			}
			idempotencyBase := fmt.Sprintf("company_collab_submit_%d", updated.ID)
			for _, admin := range admins {
				idempotencyKey := fmt.Sprintf("%s_user_%d", idempotencyBase, admin.ID)
				actorID := userID
				notifReq := CreateNotificationRequest{
					UserID:         admin.ID,
					ActorID:        &actorID,
					Type:           "company_collaboration_submitted",
					Title:          "Pengajuan Kolaborasi Baru",
					Message:        fmt.Sprintf("%s mengirim pengajuan kolaborasi baru dan menunggu pemeriksaan.", companyName),
					Data: map[string]interface{}{
						"submission_id":   updated.ID,
						"submission_type": "company_collaboration",
						"company":         companyName,
						"title":           updated.Title,
						"sender_id":       userID,
					},
					TargetType:     "company_collaboration",
					TargetKey:      "companyCollaborations",
					TargetID:       fmt.Sprintf("%d", updated.ID),
					IdempotencyKey: &idempotencyKey,
				}

				if _, err := s.notifSvc.CreateNotification(notifReq); err != nil && !errors.Is(err, ErrNotificationDuplicate) {
					log.Printf("[notification] Warning: Gagal membuat notifikasi untuk admin ID %d: %v", admin.ID, err)
				}
			}
		}
	}

	// Self-notification: Konfirmasi untuk Company yang mengirim pengajuan
	if s.notifSvc != nil {
		selfIdempotencyKey := fmt.Sprintf("company_collab_submit_%d_self_%d", updated.ID, userID)
		selfNotifReq := CreateNotificationRequest{
			UserID:  userID,
			Type:    "company_collaboration_submitted",
			Title:   "Pengajuan Berhasil Dikirim",
			Message: "Pengajuan kolaborasi Anda berhasil dikirim ke Admin Inotal Partner dan sedang menunggu pemeriksaan.",
			Data: map[string]interface{}{
				"submission_id":   updated.ID,
				"submission_type": "company_collaboration",
				"title":           updated.Title,
			},
			TargetType:     "company_collaboration",
			TargetKey:      "companyCollaborations",
			TargetID:       fmt.Sprintf("%d", updated.ID),
			IdempotencyKey: &selfIdempotencyKey,
		}
		if _, err := s.notifSvc.CreateNotification(selfNotifReq); err != nil && !errors.Is(err, ErrNotificationDuplicate) {
			log.Printf("[notification] Warning: Gagal membuat self-notification kolaborasi untuk user ID %d: %v", userID, err)
		}
	}

	return updated, nil
}

// Delete menghapus draf kolaborasi milik user
func (s *CompanyCollaborationService) Delete(id uint, userID uint) error {
	collab, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return err
	}
	if collab == nil {
		return gorm.ErrRecordNotFound
	}

	if collab.Status != "draft" {
		return &ValidationError{Message: "Pengajuan yang sudah dikirim atau sedang diproses tidak dapat dihapus"}
	}

	return s.repo.Delete(id, userID)
}
