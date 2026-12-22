package inventory

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/inventory"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler"
	usecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/inventory"
)

type InventoryHandler struct {
	usecase usecase.InventoryUsecase
}

func NewInventoryHandler(usecase usecase.InventoryUsecase) *InventoryHandler {
	return &InventoryHandler{usecase: usecase}
}

func (h *InventoryHandler) GetStock(c *gin.Context) {
	data, err := h.usecase.GetStock()
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *InventoryHandler) GetMovements(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("productId"))

	data, err := h.usecase.GetMovements(id)
	if err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *InventoryHandler) Adjust(c *gin.Context) {
	var req dto.AdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}

	if err := h.usecase.Adjust(req, c.GetString("username")); err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil disesuaikan"})
}

func (h *InventoryHandler) Use(c *gin.Context) {
	var req dto.ConsumptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, err)
		return
	}

	if err := h.usecase.Use(req, c.GetString("username")); err != nil {
		handler.RespondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stok berhasil dikurangi"})
}
