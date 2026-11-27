package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"inotal-be/internal/service"
	"inotal-be/internal/sse"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// GetMyNotifications — GET /api/notifications
func (h *NotificationHandler) GetMyNotifications(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Pengguna tidak terautentikasi",
		})
		return
	}
	userID := userIDVal.(uint)

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	unreadOnly := c.Query("unread_only") == "true"

	resp, err := h.svc.GetNotifications(userID, page, limit, unreadOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil daftar notifikasi: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp.Data,
		"meta": gin.H{
			"total":       resp.Total,
			"page":        resp.Page,
			"limit":       resp.Limit,
			"total_pages": resp.TotalPages,
		},
	})
}

// GetMyUnreadCount — GET /api/notifications/unread-count
func (h *NotificationHandler) GetMyUnreadCount(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Pengguna tidak terautentikasi",
		})
		return
	}
	userID := userIDVal.(uint)

	resp, err := h.svc.GetUnreadCount(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menghitung notifikasi belum dibaca: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"count": resp.Count,
		},
	})
}

// MarkAsRead — PATCH /api/notifications/:id/read
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Pengguna tidak terautentikasi",
		})
		return
	}
	userID := userIDVal.(uint)

	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "ID notifikasi tidak valid",
		})
		return
	}

	if err := h.svc.MarkNotificationAsRead(uint(id), userID); err != nil {
		if errors.Is(err, service.ErrNotificationNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Notifikasi tidak ditemukan",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menandai notifikasi sebagai dibaca: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Notifikasi berhasil ditandai sebagai dibaca",
	})
}

// MarkAllAsRead — PATCH /api/notifications/read-all
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Pengguna tidak terautentikasi",
		})
		return
	}
	userID := userIDVal.(uint)

	if err := h.svc.MarkAllNotificationsAsRead(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menandai seluruh notifikasi sebagai dibaca: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Seluruh notifikasi berhasil ditandai sebagai dibaca",
	})
}

// Stream — GET /api/notifications/stream (SSE)
// Membuka koneksi Server-Sent Events untuk menerima notifikasi real-time.
// Koneksi dilindungi oleh AuthMiddleware, sehingga JWT Bearer token dikirim melalui header Authorization.
func (h *NotificationHandler) Stream(c *gin.Context) {
	sse.GetManager().HandleStream(c)
}
