package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"inotal-be/internal/service"
)

type AboutEmpoweringHandler struct {
	svc *service.AboutEmpoweringService
}

func NewAboutEmpoweringHandler(svc *service.AboutEmpoweringService) *AboutEmpoweringHandler {
	return &AboutEmpoweringHandler{svc: svc}
}

// Get — GET /api/about/empowering & GET /api/public/about/empowering
func (h *AboutEmpoweringHandler) Get(c *gin.Context) {
	config, err := h.svc.Get()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi kesalahan pada server",
		})
		return
	}

	// Sesuai schema: jika belum ada data, success: true, data: null (bukan 404)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}

// Create — POST /api/about/empowering (Admin, Super Admin)
func (h *AboutEmpoweringHandler) Create(c *gin.Context) {
	var req service.AboutEmpoweringRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format request tidak valid: " + err.Error(),
		})
		return
	}

	config, err := h.svc.Create(req)
	if err != nil {
		if errors.Is(err, service.ErrAboutEmpoweringConflict) {
			c.JSON(http.StatusConflict, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		var valErr *service.ValidationError
		if errors.As(err, &valErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": valErr.Error(),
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
		"message": "Pengaturan Memberdayakan Bisnis berhasil disimpan",
		"data":    config,
	})
}

// Update — PUT /api/about/empowering (Admin, Super Admin)
func (h *AboutEmpoweringHandler) Update(c *gin.Context) {
	var req service.AboutEmpoweringRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format request tidak valid: " + err.Error(),
		})
		return
	}

	config, err := h.svc.Update(req)
	if err != nil {
		if errors.Is(err, service.ErrAboutEmpoweringNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		var valErr *service.ValidationError
		if errors.As(err, &valErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": valErr.Error(),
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
		"message": "Pengaturan Memberdayakan Bisnis berhasil diperbarui",
		"data":    config,
	})
}

// Delete — DELETE /api/about/empowering (Admin, Super Admin)
func (h *AboutEmpoweringHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(); err != nil {
		if errors.Is(err, service.ErrAboutEmpoweringNotFound) {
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
		"message": "Pengaturan Memberdayakan Bisnis berhasil dihapus",
		"data":    nil,
	})
}
