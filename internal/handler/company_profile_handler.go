package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"inotal-be/internal/service"
)

type CompanyProfileHandler struct {
	companySvc *service.CompanyService
}

func NewCompanyProfileHandler(companySvc *service.CompanyService) *CompanyProfileHandler {
	return &CompanyProfileHandler{companySvc: companySvc}
}

// GetMyCompany — GET /api/companies/me
func (h *CompanyProfileHandler) GetMyCompany(c *gin.Context) {
	val, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	userID, ok := val.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak valid",
		})
		return
	}

	company, err := h.companySvc.GetByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Berhasil mengambil profil perusahaan",
		"data":    company,
	})
}

// UpsertMyCompany — PUT /api/companies/me
func (h *CompanyProfileHandler) UpsertMyCompany(c *gin.Context) {
	val, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	userID, ok := val.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "User ID tidak valid",
		})
		return
	}

	var req service.UpsertCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data tidak valid: " + err.Error(),
		})
		return
	}

	company, err := h.companySvc.UpsertByUserID(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Profil perusahaan berhasil disimpan",
		"data":    company,
	})
}

// ListCompanies — GET /api/companies (admin & super_admin)
// Sumber kartu "Collaborating Companies" di dashboard: profil perusahaan nyata
// beserta jumlah proyek/kolaborasi yang sudah disubmit.
func (h *CompanyProfileHandler) ListCompanies(c *gin.Context) {
	companies, err := h.companySvc.ListWithActivity()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil daftar perusahaan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Berhasil mengambil daftar perusahaan",
		"data":    companies,
	})
}
