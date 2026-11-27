package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"inotal-be/internal/repository"
	"inotal-be/internal/service"
)

type ContactMessageHandler struct {
	svc *service.ContactMessageService
}

func NewContactMessageHandler(svc *service.ContactMessageService) *ContactMessageHandler {
	return &ContactMessageHandler{svc: svc}
}

// SubmitContact — POST /api/public/contacts & POST /api/contacts (Public)
func (h *ContactMessageHandler) SubmitContact(c *gin.Context) {
	var req service.SubmitContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format request tidak valid: " + err.Error(),
		})
		return
	}

	res, err := h.svc.SubmitMessage(req)
	if err != nil {
		var valErr *service.ValidationError
		if errors.As(err, &valErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": valErr.Message,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Pesan Anda berhasil dikirim",
		"data":    res,
	})
}

// GetAllContacts — GET /api/contacts (Admin)
func (h *ContactMessageHandler) GetAllContacts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")
	status := c.Query("status")

	filter := repository.ContactMessageFilter{
		Search: search,
		Status: status,
		Page:   page,
		Limit:  limit,
	}

	list, total, stats, err := h.svc.GetAll(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Berhasil mengambil daftar pesan kontak",
		"data":    list,
		"stats":   stats,
		"meta": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	})
}

// GetContactByID — GET /api/contacts/:id (Admin)
func (h *ContactMessageHandler) GetContactByID(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return
	}

	res, err := h.svc.GetByID(id)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Berhasil mengambil detail pesan kontak",
		"data":    res,
	})
}

// MarkRead — PATCH /api/contacts/:id/read (Admin)
// Juga mendukung body { is_read: true|false } jika dikirim via PATCH /api/contacts/:id/read
func (h *ContactMessageHandler) MarkRead(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return
	}

	isRead := true
	var req service.MarkContactReadRequest
	if err := c.ShouldBindJSON(&req); err == nil && req.IsRead != nil {
		isRead = *req.IsRead
	}

	res, err := h.svc.SetReadStatus(id, isRead)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status pesan berhasil diperbarui",
		"data":    res,
	})
}

// MarkUnread — PATCH /api/contacts/:id/unread (Admin)
func (h *ContactMessageHandler) MarkUnread(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return
	}

	res, err := h.svc.SetReadStatus(id, false)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status pesan berhasil ditandai belum dibaca",
		"data":    res,
	})
}

// DeleteContact — DELETE /api/contacts/:id (Admin)
func (h *ContactMessageHandler) DeleteContact(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		return
	}

	if err := h.svc.Delete(id); err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Pesan kontak berhasil dihapus",
	})
}
