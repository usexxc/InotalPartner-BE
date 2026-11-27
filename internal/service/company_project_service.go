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

var allowedProjectCategories = map[string]bool{
	"Pengembangan perangkat lunak": true,
	"Desain":                       true,
	"Infrastruktur TI":             true,
	"Konsultasi":                   true,
	"Lainnya":                      true,
}

var allowedProjectPayments = map[string]bool{
	"Per termin":           true,
	"Setelah selesai":      true,
	"Bulanan":              true,
	"Kesepakatan bersama":  true,
}

var allowedProjectWorkModes = map[string]bool{
	"Di kantor":  true,
	"Jarak jauh": true,
	"Hibrida":    true,
}

type ProjectRequest struct {
	Title        string `json:"title"`
	Company      string `json:"company"`
	Location     string `json:"location"`
	ContactEmail string `json:"contact_email"`
	Category     string `json:"category"`
	Budget       *int64 `json:"budget"`
	Payment      string `json:"payment"`
	WorkMode     string `json:"work_mode"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"end_date"`
	Description  string `json:"description"`
	Requirements string `json:"requirements"`
}

type CompanyProjectService struct {
	repo         *repository.CompanyProjectRepository
	notifSvc     *NotificationService
	userRepo     *repository.UserRepository
}

func NewCompanyProjectService(
	repo *repository.CompanyProjectRepository,
	notifSvc *NotificationService,
	userRepo *repository.UserRepository,
) *CompanyProjectService {
	return &CompanyProjectService{
		repo:     repo,
		notifSvc: notifSvc,
		userRepo: userRepo,
	}
}

func (s *CompanyProjectService) validate(req *ProjectRequest) error {
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		return &ValidationError{Message: "Judul proyek wajib diisi"}
	}
	if len(req.Title) > 150 {
		return &ValidationError{Message: "Judul proyek maksimal 150 karakter"}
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
		return &ValidationError{Message: "Bidang proyek wajib dipilih"}
	}
	if !allowedProjectCategories[req.Category] {
		return &ValidationError{Message: "Pilihan bidang proyek tidak valid"}
	}

	if req.Budget == nil {
		return &ValidationError{Message: "Anggaran proyek wajib diisi"}
	}
	if *req.Budget < 1 {
		return &ValidationError{Message: "Anggaran proyek minimal 1"}
	}

	req.Payment = strings.TrimSpace(req.Payment)
	if req.Payment == "" {
		return &ValidationError{Message: "Skema pembayaran wajib dipilih"}
	}
	if !allowedProjectPayments[req.Payment] {
		return &ValidationError{Message: "Pilihan skema pembayaran tidak valid"}
	}

	req.WorkMode = strings.TrimSpace(req.WorkMode)
	if req.WorkMode == "" {
		return &ValidationError{Message: "Sistem kerja wajib dipilih"}
	}
	if !allowedProjectWorkModes[req.WorkMode] {
		return &ValidationError{Message: "Pilihan sistem kerja tidak valid"}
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
		return &ValidationError{Message: "Target selesai wajib diisi"}
	}
	parsedEnd, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return &ValidationError{Message: "Format target selesai harus YYYY-MM-DD"}
	}

	if parsedEnd.Before(parsedStart) {
		return &ValidationError{Message: "Target selesai tidak boleh lebih awal daripada tanggal mulai"}
	}

	req.Description = strings.TrimSpace(req.Description)
	if req.Description == "" {
		return &ValidationError{Message: "Ruang lingkup proyek wajib diisi"}
	}
	if len(req.Description) > 5000 {
		return &ValidationError{Message: "Ruang lingkup proyek maksimal 5.000 karakter"}
	}

	req.Requirements = strings.TrimSpace(req.Requirements)
	if req.Requirements == "" {
		return &ValidationError{Message: "Hasil akhir dan keahlian yang dibutuhkan wajib diisi"}
	}
	if len(req.Requirements) > 3000 {
		return &ValidationError{Message: "Hasil akhir dan keahlian maksimal 3.000 karakter"}
	}

	return nil
}

// Create membuat draf pengajuan proyek baru
func (s *CompanyProjectService) Create(userID uint, req ProjectRequest) (*model.CompanyProject, error) {
	if err := s.validate(&req); err != nil {
		return nil, err
	}

	project := &model.CompanyProject{
		UserID:       userID,
		Title:        req.Title,
		Company:      req.Company,
		Location:     req.Location,
		ContactEmail: req.ContactEmail,
		Category:     req.Category,
		Budget:       *req.Budget,
		Payment:      req.Payment,
		WorkMode:     req.WorkMode,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
		Description:  req.Description,
		Requirements: req.Requirements,
		Status:       "draft",
	}

	if err := s.repo.Create(project); err != nil {
		return nil, err
	}

	return project, nil
}

// GetAllByUserID mengambil seluruh daftar proyek milik user
func (s *CompanyProjectService) GetAllByUserID(userID uint) ([]model.CompanyProject, error) {
	return s.repo.FindAllByUserID(userID)
}

// GetByIDAndUserID mengambil detail satu proyek milik user
func (s *CompanyProjectService) GetByIDAndUserID(id uint, userID uint) (*model.CompanyProject, error) {
	project, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return project, nil
}

// Update memperbarui draf proyek milik user
func (s *CompanyProjectService) Update(id uint, userID uint, req ProjectRequest) (*model.CompanyProject, error) {
	project, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if project.Status != "draft" {
		return nil, &ValidationError{Message: "Pengajuan yang sudah dikirim atau sedang diproses tidak dapat diubah"}
	}

	if err := s.validate(&req); err != nil {
		return nil, err
	}

	project.Title = req.Title
	project.Company = req.Company
	project.Location = req.Location
	project.ContactEmail = req.ContactEmail
	project.Category = req.Category
	project.Budget = *req.Budget
	project.Payment = req.Payment
	project.WorkMode = req.WorkMode
	project.StartDate = req.StartDate
	project.EndDate = req.EndDate
	project.Description = req.Description
	project.Requirements = req.Requirements

	if err := s.repo.Update(project); err != nil {
		return nil, err
	}

	return project, nil
}

// Submit mengajukan proyek dari status draft ke pending
func (s *CompanyProjectService) Submit(id uint, userID uint) (*model.CompanyProject, error) {
	project, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return nil, gorm.ErrRecordNotFound
	}

	if project.Status != "draft" {
		return nil, &ValidationError{Message: "Pengajuan sudah dikirim dan sedang menunggu pemeriksaan"}
	}

	currentReq := ProjectRequest{
		Title:        project.Title,
		Company:      project.Company,
		Location:     project.Location,
		ContactEmail: project.ContactEmail,
		Category:     project.Category,
		Budget:       &project.Budget,
		Payment:      project.Payment,
		WorkMode:     project.WorkMode,
		StartDate:    project.StartDate,
		EndDate:      project.EndDate,
		Description:  project.Description,
		Requirements: project.Requirements,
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
			log.Printf("[notification] Warning: Gagal mencari admin penerima notifikasi proyek: %v", adminErr)
		} else {
			companyName := strings.TrimSpace(updated.Company)
			if companyName == "" {
				companyName = "Company"
			}
			idempotencyBase := fmt.Sprintf("company_project_submit_%d", updated.ID)
			for _, admin := range admins {
				idempotencyKey := fmt.Sprintf("%s_user_%d", idempotencyBase, admin.ID)
				actorID := userID
				notifReq := CreateNotificationRequest{
					UserID:         admin.ID,
					ActorID:        &actorID,
					Type:           "company_project_submitted",
					Title:          "Pengajuan Proyek Berbayar Baru",
					Message:        fmt.Sprintf("%s mengirim pengajuan proyek berbayar dan menunggu pemeriksaan.", companyName),
					Data: map[string]interface{}{
						"submission_id":   updated.ID,
						"submission_type": "company_project",
						"company":         companyName,
						"title":           updated.Title,
						"sender_id":       userID,
					},
					TargetType:     "company_project",
					TargetKey:      "companyProjects",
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
		selfIdempotencyKey := fmt.Sprintf("company_project_submit_%d_self_%d", updated.ID, userID)
		selfNotifReq := CreateNotificationRequest{
			UserID:  userID,
			Type:    "company_project_submitted",
			Title:   "Pengajuan Berhasil Dikirim",
			Message: "Pengajuan proyek berbayar Anda berhasil dikirim ke Admin Inotal Partner dan sedang menunggu pemeriksaan.",
			Data: map[string]interface{}{
				"submission_id":   updated.ID,
				"submission_type": "company_project",
				"title":           updated.Title,
			},
			TargetType:     "company_project",
			TargetKey:      "companyProjects",
			TargetID:       fmt.Sprintf("%d", updated.ID),
			IdempotencyKey: &selfIdempotencyKey,
		}
		if _, err := s.notifSvc.CreateNotification(selfNotifReq); err != nil && !errors.Is(err, ErrNotificationDuplicate) {
			log.Printf("[notification] Warning: Gagal membuat self-notification proyek untuk user ID %d: %v", userID, err)
		}
	}

	return updated, nil
}

// Delete menghapus draf proyek milik user
func (s *CompanyProjectService) Delete(id uint, userID uint) error {
	project, err := s.repo.FindByIDAndUserID(id, userID)
	if err != nil {
		return err
	}
	if project == nil {
		return gorm.ErrRecordNotFound
	}

	if project.Status != "draft" {
		return &ValidationError{Message: "Pengajuan yang sudah dikirim atau sedang diproses tidak dapat dihapus"}
	}

	return s.repo.Delete(id, userID)
}
