package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"inotal-be/internal/model"
	"inotal-be/internal/repository"
)

// Sentinel errors untuk PushSubscriptionService
var (
	ErrInvalidSubscription = errors.New("data subscription tidak valid")
	ErrSubscriptionNotFound = errors.New("subscription tidak ditemukan")
)

// ─── DTOs ─────────────────────────────────────────────────────────────────────

type SubscribeRequest struct {
	Endpoint  string `json:"endpoint" binding:"required"`
	P256dh    string `json:"p256dh" binding:"required"`
	Auth      string `json:"auth" binding:"required"`
	UserAgent string `json:"user_agent,omitempty"`
}

type UnsubscribeRequest struct {
	Endpoint string `json:"endpoint" binding:"required"`
}

// ─── Service ──────────────────────────────────────────────────────────────────

type PushSubscriptionService struct {
	pushSubscriptionRepo *repository.PushSubscriptionRepository
	userRepo             *repository.UserRepository
}

func NewPushSubscriptionService(
	pushSubscriptionRepo *repository.PushSubscriptionRepository,
	userRepo *repository.UserRepository,
) *PushSubscriptionService {
	return &PushSubscriptionService{
		pushSubscriptionRepo: pushSubscriptionRepo,
		userRepo:             userRepo,
	}
}

// decodeBase64URL mendecode string base64url baik dengan padding maupun tanpa padding.
func decodeBase64URL(s string) ([]byte, error) {
	// Coba raw URL encoding (tanpa padding)
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err == nil {
		return b, nil
	}
	// Fallback standard URL encoding (dengan padding)
	return base64.URLEncoding.DecodeString(s)
}

// Subscribe mendaftarkan atau memperbarui subscription Web Push milik user.
// Menangani validasi ketat HTTPS endpoint, decoding cryptographic keys RFC 8291,
// serta perpindahan kepemilikan perangkat antar user (safe account transfer) secara atomic.
func (s *PushSubscriptionService) Subscribe(userID uint, req SubscribeRequest) (*model.PushSubscription, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user_id tidak valid", ErrInvalidSubscription)
	}

	endpoint := strings.TrimSpace(req.Endpoint)
	p256dh := strings.TrimSpace(req.P256dh)
	auth := strings.TrimSpace(req.Auth)
	userAgent := strings.TrimSpace(req.UserAgent)

	if endpoint == "" || p256dh == "" || auth == "" {
		return nil, fmt.Errorf("%w: endpoint, p256dh, dan auth wajib diisi", ErrInvalidSubscription)
	}

	// 1. Validasi Endpoint URL
	// Wajib valid absolute URL, scheme HTTPS, host tidak kosong, dan tidak mengandung userinfo
	parsedURL, err := url.ParseRequestURI(endpoint)
	if err != nil {
		return nil, fmt.Errorf("%w: format endpoint bukan URL yang valid", ErrInvalidSubscription)
	}
	if !strings.EqualFold(parsedURL.Scheme, "https") {
		return nil, fmt.Errorf("%w: endpoint wajib menggunakan protokol HTTPS", ErrInvalidSubscription)
	}
	if parsedURL.Host == "" {
		return nil, fmt.Errorf("%w: host endpoint tidak boleh kosong", ErrInvalidSubscription)
	}
	if parsedURL.User != nil {
		return nil, fmt.Errorf("%w: endpoint tidak boleh memuat userinfo", ErrInvalidSubscription)
	}

	// 2. Validasi Kunci Kriptografi Web Push
	// p256dh: Uncompressed elliptic curve P-256 public key (RFC 8291), panjang tepat 65 bytes dengan prefix 0x04
	p256dhBytes, err := decodeBase64URL(p256dh)
	if err != nil || len(p256dhBytes) == 0 {
		return nil, fmt.Errorf("%w: p256dh harus berupa Base64URL yang valid", ErrInvalidSubscription)
	}
	if len(p256dhBytes) != 65 || p256dhBytes[0] != 0x04 {
		return nil, fmt.Errorf("%w: p256dh bukan public key P-256 uncompressed yang valid (panjang 65 bytes, prefix 0x04)", ErrInvalidSubscription)
	}

	// auth: Authentication secret (RFC 8291), panjang tepat 16 bytes
	authBytes, err := decodeBase64URL(auth)
	if err != nil || len(authBytes) == 0 {
		return nil, fmt.Errorf("%w: auth harus berupa Base64URL yang valid", ErrInvalidSubscription)
	}
	if len(authBytes) != 16 {
		return nil, fmt.Errorf("%w: auth secret harus berukuran tepat 16 bytes", ErrInvalidSubscription)
	}

	// 3. Validasi apakah user terdaftar aktif
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal memvalidasi user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("%w: user dengan ID %d tidak ditemukan", ErrInvalidSubscription, userID)
	}

	sub := &model.PushSubscription{
		UserID:    userID,
		Endpoint:  endpoint,
		P256dh:    p256dh,
		Auth:      auth,
		UserAgent: userAgent,
	}

	// 4. UpsertSubscription menjalankan PostgreSQL ON CONFLICT (endpoint) DO UPDATE secara atomic:
	// - Jika endpoint belum ada: INSERT
	// - Jika endpoint sudah ada (baik user sama atau user lain): UPDATE user_id, keys, user_agent, updated_at
	// Catatan Keamanan: Validasi di sini adalah syntactic & cryptographic shape validation.
	// Perlindungan SSRF penuh (DNS resolving & IP filtering private ranges) wajib diimplementasikan di Web Push dispatcher saat outgoing request dikirimkan.
	if err := s.pushSubscriptionRepo.UpsertSubscription(sub); err != nil {
		return nil, fmt.Errorf("gagal menyimpan push subscription: %w", err)
	}

	return sub, nil
}

// Unsubscribe menghapus subscription berdasarkan endpoint dan kepemilikan UserID.
// Idempotent: jika subscription sudah tidak ada, tidak dianggap error fatal.
func (s *PushSubscriptionService) Unsubscribe(userID uint, endpoint string) error {
	if userID == 0 {
		return fmt.Errorf("%w: user_id tidak valid", ErrInvalidSubscription)
	}

	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return fmt.Errorf("%w: endpoint wajib diisi", ErrInvalidSubscription)
	}

	if err := s.pushSubscriptionRepo.DeleteByEndpointAndUserID(endpoint, userID); err != nil {
		return fmt.Errorf("gagal menghapus push subscription: %w", err)
	}

	return nil
}

// GetSubscriptionsByUserID mengambil semua push subscription aktif milik user (mendukung multi-device).
func (s *PushSubscriptionService) GetSubscriptionsByUserID(userID uint) ([]model.PushSubscription, error) {
	if userID == 0 {
		return nil, fmt.Errorf("%w: user_id tidak valid", ErrInvalidSubscription)
	}

	subs, err := s.pushSubscriptionRepo.FindAllByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil push subscriptions: %w", err)
	}

	return subs, nil
}
