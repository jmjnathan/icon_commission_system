package commission

import (
	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/commission"
)

func RegisterCommissionRoutes(rg *gin.RouterGroup, h *handler.CommissionHandler) {
	rg.GET("/commissions/get-list", h.GetAll)
	rg.GET("/commissions/:id", h.GetByID)
	rg.DELETE("/commissions/:id/progress/:progressId", h.DeleteProgress)
	rg.PATCH("/commissions/:id/shipping", h.UpdateShipping)
	rg.POST("/commissions/:id/share", h.Share)
	rg.DELETE("/commissions/:id/share", h.Unshare)
	rg.POST("/commissions/create", h.Create)
	rg.PUT("/commissions/edit/:id", h.Update)
	rg.PATCH("/commissions/edit/:id/status", h.UpdateStatus)
	rg.DELETE("/commissions/delete/:id", h.Delete)
	rg.POST("/commissions/:id/payments", h.AddPayment)
	rg.DELETE("/commissions/:id/payments/:paymentId", h.DeletePayment)
}

// RegisterPublicRoutes berisi rute yang dibuka client tanpa login.
func RegisterPublicRoutes(router *gin.Engine, h *handler.CommissionHandler) {
	router.GET("/public/tracking/:token", h.GetPublicTracking)
}

// RegisterSharedRoutes berisi rute yang boleh dipakai pelukis dan admin.
func RegisterSharedRoutes(rg *gin.RouterGroup, h *handler.CommissionHandler) {
	rg.GET("/painter/orders", h.GetPainterOrders)
	rg.DELETE("/painter/orders/:id/progress/:progressId", h.DeleteOwnProgress)
	rg.GET("/commissions/:id/progress", h.GetProgress)
	rg.POST("/commissions/:id/progress", h.AddProgress)
}
