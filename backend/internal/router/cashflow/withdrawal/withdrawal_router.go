package withdrawal

import (
	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/cashflow/withdrawal"
)

func RegisterWithdrawalRoutes(rg *gin.RouterGroup, h *handler.WithdrawalHandler) {
	rg.GET("/cashflow/withdrawals", h.GetAll)
	rg.GET("/cashflow/withdrawals/summary", h.Summary)
	rg.GET("/cashflow/withdrawals/:id", h.GetByID)
	rg.POST("/cashflow/withdrawals", h.Create)
	rg.PUT("/cashflow/withdrawals/:id", h.Update)
	rg.DELETE("/cashflow/withdrawals/:id", h.Delete)
}
