package commission

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
)

func isPainter(c *gin.Context) bool { return c.GetString("role") == admin.RolePainter }

func (h *CommissionHandler) GetProgress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	result, err := h.usecase.GetProgress(uint(id))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *CommissionHandler) AddProgress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.CommissionProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}

	result, err := h.usecase.AddProgress(uint(id), req, c.GetString("username"), isPainter(c))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": result})
}

func (h *CommissionHandler) DeleteProgress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	progressID, _ := strconv.Atoi(c.Param("progressId"))

	if err := h.usecase.DeleteProgress(uint(id), uint(progressID)); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil dihapus"})
}

func (h *CommissionHandler) GetPainterOrders(c *gin.Context) {
	// Admin memantau semua ikon.
	painter := ""
	if isPainter(c) {
		painter = c.GetString("username")
	}
	orders, err := h.usecase.GetPainterOrders(painter)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": orders})
}

func (h *CommissionHandler) DeleteOwnProgress(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	progressID, _ := strconv.Atoi(c.Param("progressId"))

	if err := h.usecase.DeleteOwnProgress(uint(id), uint(progressID), c.GetString("username")); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil dihapus"})
}
