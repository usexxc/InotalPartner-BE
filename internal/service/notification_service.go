package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
	"inotal-be/internal/sse"
)

// Sentinel errors untuk NotificationService
var (
	ErrNotificationNotFound  = errors.New("notifikasi tidak ditemukan")
	ErrNotificationDuplicate = errors.New("notifikasi dengan idempotency key ini sudah pernah diproses")
	ErrInvalidNotification   = errors.New("input data notifikasi tidak valid")
)

// isPostgresUniqueViolation memeriksa apakah error database merupakan PostgreSQL unique violation (SQLSTATE 23505)
// dan berasal dari index composite idempotency idx_notifications_user_idempotency.
func isPostgresUniqueViolation(err error, constraintName string) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			if constraintName == "" || strings.Contains(pgErr.ConstraintName, constraintName) {
				return true
			}
		}
	}
	return false
}

// ─── DTOs ─────────────────────────────────────────────────────────────────────

type CreateNotificationRequest struct {
	UserID         uint                   `json:"user_id" binding:"required"`
	ActorID        *uint                  `json:"actor_id,omitempty"`
	Type           string                 `json:"type" binding:"required"`
	Title          string                 `json:"title" binding:"required,max=200"`
	Message        string                 `json:"message" binding:"required"`
	Data           map[string]interface{} `json:"data,omitempty"`
	TargetType     string                 `json:"target_type" binding:"required,max=50"`
	TargetKey      string                 `json:"target_key" binding:"required,max=100"`
	TargetID       string                 `json:"target_id,omitempty"`
	IdempotencyKey *string                `json:"idempotency_key,omitempty"`
}

type NotificationListResponse struct {
	Data       []model.Notification `json:"data"`
	Total      int64                `json:"total"`
	Page       int                  `json:"page"`
	Limit      int                  `json:"limit"`
	TotalPages int                  `json:"total_pages"`
}

type UnreadCountResponse struct {
	Count int64 `json:"count"`
}

// ─── Service ──────────────────────────────────────────────────────────────────

type NotificationService struct {
	notificationRepo *repository.NotificationRepository
	userRepo         *repository.UserRepository
}

func NewNotificationService(
	notificationRepo *repository.NotificationRepository,
	userRepo *repository.UserRepository,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		userRepo:         userRepo,
	}
}

// CreateNotification memvalidasi penerima dan konten, mengecek idempotensi, serta menyimpan notifikasi baru.
// Menerapkan penanganan idempotent race condition dengan pengecekan Unscoped.
func (s *NotificationService) CreateNotification(req CreateNotificationRequest) (*model.Notification, error) {
	// 1. Validasi input wajib
	if req.UserID == 0 {
		return nil, fmt.Errorf("%w: user_id penerima wajib diisi", ErrInvalidNotification)
	}
	req.Type = strings.TrimSpace(req.Type)
	req.Title = strings.TrimSpace(req.Title)
	req.Message = strings.TrimSpace(req.Message)
	req.TargetType = strings.TrimSpace(req.TargetType)
	req.TargetKey = strings.TrimSpace(req.TargetKey)
	req.TargetID = strings.TrimSpace(req.TargetID)

	if req.Type == "" || req.Title == "" || req.Message == "" || req.TargetType == "" || req.TargetKey == "" {
		return nil, fmt.Errorf("%w: type, title, message, target_type, dan target_key wajib diisi", ErrInvalidNotification)
	}

	// 2. Validasi keberadaan penerima (UserID)
	recipient, err := s.userRepo.FindByID(req.UserID)
	if err != nil {
		return nil, fmt.Errorf("gagal memvalidasi penerima notifikasi: %w", err)
	}
	if recipient == nil {
		return nil, fmt.Errorf("%w: penerima notifikasi dengan ID %d tidak ditemukan", ErrInvalidNotification, req.UserID)
	}

	// 3. Validasi actor jika disediakan
	if req.ActorID != nil && *req.ActorID > 0 {
		actor, err := s.userRepo.FindByID(*req.ActorID)
		if err != nil {
			return nil, fmt.Errorf("gagal memvalidasi actor notifikasi: %w", err)
		}
		if actor == nil {
			return nil, fmt.Errorf("%w: actor notifikasi dengan ID %d tidak ditemukan", ErrInvalidNotification, *req.ActorID)
		}
	} else {
		req.ActorID = nil
	}

	// 4. Normalisasi dan Cek IdempotencyKey jika ada
	var cleanIdempotencyKey *string
	if req.IdempotencyKey != nil {
		trimmed := strings.TrimSpace(*req.IdempotencyKey)
		if trimmed != "" {
			cleanIdempotencyKey = &trimmed

			// Cek termasuk data soft-deleted (Unscoped) karena PostgreSQL unique index tetap berlaku pada soft-deleted records
			existing, err := s.notificationRepo.FindByIdempotencyKeyUnscoped(req.UserID, *cleanIdempotencyKey)
			if err != nil {
				return nil, fmt.Errorf("gagal memeriksa idempotency key: %w", err)
			}
			if existing != nil {
				// Record sudah pernah dibuat sebelumnya untuk user ini
				return existing, ErrNotificationDuplicate
			}
		}
	}

	// 5. Normalisasi data JSONB
	notifData := model.JSONB{}
	if req.Data != nil {
		notifData = model.JSONB(req.Data)
	}

	notif := &model.Notification{
		UserID:         req.UserID,
		ActorID:        req.ActorID,
		Type:           req.Type,
		Title:          req.Title,
		Message:        req.Message,
		Data:           notifData,
		TargetType:     req.TargetType,
		TargetKey:      req.TargetKey,
		TargetID:       req.TargetID,
		IdempotencyKey: cleanIdempotencyKey,
	}

	// 6. Simpan ke database
	if err := s.notificationRepo.Create(notif); err != nil {
		// Periksa apakah error disebabkan oleh PostgreSQL unique constraint violation (SQLSTATE 23505)
		// khusus pada composite unique index idx_notifications_user_idempotency
		if cleanIdempotencyKey != nil && isPostgresUniqueViolation(err, "idx_notifications_user_idempotency") {
			// Rollback savepoint agar transaksi (jika dipanggil dalam unit-of-work) tidak berstatus aborted
			s.notificationRepo.RollbackToSavePoint()

			// Verifikasi ulang bahwa record yang ada benar-benar milik UserID dan IdempotencyKey yang diminta (termasuk soft-deleted)
			existing, findErr := s.notificationRepo.FindByIdempotencyKeyUnscoped(req.UserID, *cleanIdempotencyKey)
			if findErr == nil && existing != nil {
				return existing, ErrNotificationDuplicate
			}
		}
		return nil, fmt.Errorf("gagal menyimpan notifikasi: %w", err)
	}

	// 7. Broadcast via SSE ke koneksi aktif milik penerima (non-blocking, best-effort)
	sse.GetManager().BroadcastToUser(notif.UserID, "notification.created", notif)

	return notif, nil
}

// GetNotifications mengambil daftar notifikasi milik user dengan pagination dan filter unread_only.
func (s *NotificationService) GetNotifications(userID uint, page, limit int, unreadOnly bool) (*NotificationListResponse, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user_id tidak valid", ErrInvalidNotification)
	}

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	items, total, err := s.notificationRepo.FindAllByUserID(userID, page, limit, unreadOnly)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar notifikasi: %w", err)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return &NotificationListResponse{
		Data:       items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

// GetNotificationByID mengambil satu notifikasi spesifik dengan membatasi kepemilikan UserID.
func (s *NotificationService) GetNotificationByID(id uint, userID uint) (*model.Notification, error) {
	if id == 0 || userID == 0 {
		return nil, fmt.Errorf("%w: id dan user_id wajib diisi", ErrInvalidNotification)
	}

	notif, err := s.notificationRepo.FindByID(id, userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail notifikasi: %w", err)
	}
	if notif == nil {
		return nil, ErrNotificationNotFound
	}

	return notif, nil
}

// GetUnreadCount menghitung jumlah notifikasi yang belum dibaca milik user.
func (s *NotificationService) GetUnreadCount(userID uint) (*UnreadCountResponse, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user_id tidak valid", ErrInvalidNotification)
	}

	count, err := s.notificationRepo.CountUnreadByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal menghitung notifikasi belum dibaca: %w", err)
	}

	return &UnreadCountResponse{Count: count}, nil
}

// MarkNotificationAsRead menandai satu notifikasi milik user sebagai dibaca (idempotent).
func (s *NotificationService) MarkNotificationAsRead(id uint, userID uint) error {
	if id == 0 || userID == 0 {
		return fmt.Errorf("%w: id dan user_id wajib diisi", ErrInvalidNotification)
	}

	notif, err := s.notificationRepo.FindByID(id, userID)
	if err != nil {
		return fmt.Errorf("gagal memeriksa notifikasi: %w", err)
	}
	if notif == nil {
		return ErrNotificationNotFound
	}

	// Jika sudah dibaca, return nil tanpa error (idempotent)
	if notif.ReadAt != nil {
		return nil
	}

	now := time.Now()
	if err := s.notificationRepo.MarkAsRead(id, userID, now); err != nil {
		return fmt.Errorf("gagal menandai notifikasi sebagai dibaca: %w", err)
	}

	return nil
}

// MarkAllNotificationsAsRead menandai seluruh notifikasi belum dibaca milik user sebagai dibaca secara batch.
func (s *NotificationService) MarkAllNotificationsAsRead(userID uint) error {
	if userID == 0 {
		return fmt.Errorf("%w: user_id tidak valid", ErrInvalidNotification)
	}

	now := time.Now()
	if err := s.notificationRepo.MarkAllAsRead(userID, now); err != nil {
		return fmt.Errorf("gagal menandai seluruh notifikasi sebagai dibaca: %w", err)
	}

	return nil
}
