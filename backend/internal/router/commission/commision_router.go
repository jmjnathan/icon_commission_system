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
	rg.PATCH("/commissions/:id/revisions/:revisionId", h.SetRevisionFee)
	rg.DELETE("/commissions/:id/revisions/:revisionId", h.DeleteRevision)
	rg.POST("/commissions/create", h.Create)
	rg.PUT("/commissions/edit/:id", h.Update)
	rg.PATCH("/commissions/edit/:id/status", h.UpdateStatus)
	rg.DELETE("/commissions/delete/:id", h.Delete)
	rg.PATCH("/commissions/items/:itemId/painter", h.AssignPainter)
	rg.POST("/commissions/:id/payments", h.AddPayment)
	rg.DELETE("/commissions/:id/payments/:paymentId", h.DeletePayment)
}

// RegisterPublicRoutes berisi rute yang dibuka client tanpa login.
func RegisterPublicRoutes(router *gin.Engine, h *handler.CommissionHandler) {
	router.GET("/public/tracking/:token", h.GetPublicTracking)
	router.POST("/public/tracking/:token/revisions", h.RequestRevision)
	router.POST("/public/tracking/:token/approve", h.ApproveItem)
}

// RegisterSharedRoutes berisi rute yang boleh dipakai pelukis dan admin.
func RegisterSharedRoutes(rg *gin.RouterGroup, h *handler.CommissionHandler) {
	rg.GET("/painter/orders", h.GetPainterOrders)
	rg.DELETE("/painter/orders/:id/progress/:progressId", h.DeleteOwnProgress)
	rg.GET("/commissions/:id/progress", h.GetProgress)
	rg.POST("/commissions/:id/progress", h.AddProgress)
}

// RegisterPainterRoutes mengubah papan kerja. Admin hanya memantau lewat
// GET /painter/orders.
func RegisterPainterRoutes(rg *gin.RouterGroup, h *handler.CommissionHandler) {
	rg.POST("/painter/orders/:id/start", h.StartOrder)
	rg.POST("/painter/orders/:id/cancel-start", h.CancelStart)
	rg.PATCH("/painter/items/:itemId/steps/:step", h.MoveStep)
	rg.POST("/painter/items/:itemId/gold-leaf", h.AddGoldLeaf)
	rg.DELETE("/painter/items/:itemId/gold-leaf/:usageId", h.DeleteGoldLeaf)
	rg.POST("/painter/orders/:id/revisions/:revisionId/done", h.CompleteRevision)
}
