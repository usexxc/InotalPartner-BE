package repository

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"inotal-be/internal/model"
)

var (
	ErrInvalidPosition = errors.New("posisi tidak valid")
)

type AboutCardRepository struct {
	db *gorm.DB
}

func NewAboutCardRepository(db *gorm.DB) *AboutCardRepository {
	return &AboutCardRepository{db: db}
}

// FindAll mengambil seluruh kartu diurutkan berdasarkan sort_order ASC, id ASC.
func (r *AboutCardRepository) FindAll() ([]model.AboutCard, error) {
	var cards []model.AboutCard
	err := r.db.
		Order("sort_order ASC, id ASC").
		Find(&cards).Error
	if err != nil {
		return nil, err
	}
	if cards == nil {
		cards = []model.AboutCard{}
	}
	return cards, nil
}

// FindByID mengambil kartu berdasarkan ID.
func (r *AboutCardRepository) FindByID(id uint) (*model.AboutCard, error) {
	var card model.AboutCard
	err := r.db.First(&card, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("kartu tidak ditemukan")
	}
	if err != nil {
		return nil, err
	}
	return &card, nil
}

// Count menghitung jumlah kartu saat ini.
func (r *AboutCardRepository) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.AboutCard{}).Count(&count).Error
	return count, err
}

// CreateWithPosition membuat kartu baru pada posisi tertentu dalam transaksi aman konkuren.
// Posisi p harus dalam rentang 1..N+1. Kartu pada posisi p dan sesudahnya digeser ke bawah.
func (r *AboutCardRepository) CreateWithPosition(card *model.AboutCard) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Kunci tabel secara eksklusif agar aman bahkan ketika tabel masih kosong
		if err := tx.Exec("LOCK TABLE about_cards IN EXCLUSIVE MODE").Error; err != nil {
			return err
		}

		var count int64
		if err := tx.Model(&model.AboutCard{}).Count(&count).Error; err != nil {
			return err
		}

		n := int(count)
		pos := card.SortOrder

		if pos < 1 || pos > n+1 {
			return fmt.Errorf("%w: posisi harus antara 1 dan %d", ErrInvalidPosition, n+1)
		}

		// Geser posisi yang >= pos ke bawah (tambah 1)
		// Dikerjakan secara atomik dalam EXCLUSIVE MODE
		if err := tx.Model(&model.AboutCard{}).
			Where("sort_order >= ?", pos).
			UpdateColumn("sort_order", gorm.Expr("sort_order + 1")).Error; err != nil {
			return err
		}

		return tx.Create(card).Error
	})
}

// UpdateWithPosition memperbarui kartu dan mengelola pergeseran posisi dalam transaksi aman konkuren.
func (r *AboutCardRepository) UpdateWithPosition(card *model.AboutCard) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Kunci tabel secara eksklusif
		if err := tx.Exec("LOCK TABLE about_cards IN EXCLUSIVE MODE").Error; err != nil {
			return err
		}

		// Ambil data kartu saat ini dari DB untuk mengetahui oldPosition terkini
		var currentCard model.AboutCard
		if err := tx.First(&currentCard, card.ID).Error; err != nil {
			return err
		}
		oldPosition := currentCard.SortOrder

		var count int64
		if err := tx.Model(&model.AboutCard{}).Count(&count).Error; err != nil {
			return err
		}

		n := int(count)
		newPos := card.SortOrder

		if newPos < 1 || newPos > n {
			return fmt.Errorf("%w: posisi harus antara 1 dan %d", ErrInvalidPosition, n)
		}

		if oldPosition != newPos {
			if newPos < oldPosition {
				// Pindah ke atas: geser posisi antara newPos dan oldPosition-1 ke bawah
				if err := tx.Model(&model.AboutCard{}).
					Where("id != ? AND sort_order >= ? AND sort_order < ?", card.ID, newPos, oldPosition).
					UpdateColumn("sort_order", gorm.Expr("sort_order + 1")).Error; err != nil {
					return err
				}
			} else {
				// Pindah ke bawah: geser posisi antara oldPosition+1 dan newPos ke atas
				if err := tx.Model(&model.AboutCard{}).
					Where("id != ? AND sort_order > ? AND sort_order <= ?", card.ID, oldPosition, newPos).
					UpdateColumn("sort_order", gorm.Expr("sort_order - 1")).Error; err != nil {
					return err
				}
			}
		}

		return tx.Save(card).Error
	})
}

// DeleteAndCompact menghapus kartu dan merapatkan posisi dalam transaksi aman konkuren.
func (r *AboutCardRepository) DeleteAndCompact(id uint, position int) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Kunci tabel secara eksklusif
		if err := tx.Exec("LOCK TABLE about_cards IN EXCLUSIVE MODE").Error; err != nil {
			return err
		}

		// Ambil posisi terkini dari database
		var currentCard model.AboutCard
		if err := tx.First(&currentCard, id).Error; err != nil {
			return err
		}
		pos := currentCard.SortOrder

		// Hapus kartu
		if err := tx.Delete(&model.AboutCard{}, id).Error; err != nil {
			return err
		}

		// Rapatkan: kurangi 1 untuk semua posisi di atas posisi yang dihapus
		if err := tx.Model(&model.AboutCard{}).
			Where("sort_order > ?", pos).
			UpdateColumn("sort_order", gorm.Expr("sort_order - 1")).Error; err != nil {
			return err
		}

		return nil
	})
}
