package commission

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
)

func (h *CommissionHandler) UpdateShipping(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.CommissionShippingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, err)
		return
	}

	result, err := h.usecase.UpdateShipping(uint(id), req, c.GetString("username"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *CommissionHandler) Share(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	token, err := h.usecase.Share(uint(id))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"share_token": token}})
}

func (h *CommissionHandler) Unshare(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.usecase.Unshare(uint(id)); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Link dimatikan"})
}

// GetPublicTracking tidak memakai login; token di link adalah kuncinya.
func (h *CommissionHandler) GetPublicTracking(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Robots-Tag", "noindex")

	result, err := h.usecase.GetPublicTracking(c.Param("token"))
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}
