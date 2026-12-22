package inventory

import (
	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/inventory"
)

func RegisterInventoryRoutes(rg *gin.RouterGroup, h *handler.InventoryHandler) {
	rg.GET("/inventory/stock", h.GetStock)
	rg.GET("/inventory/stock/:productId/movements", h.GetMovements)
	rg.POST("/inventory/adjustments", h.Adjust)
}
