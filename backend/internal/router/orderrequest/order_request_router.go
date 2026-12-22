package orderrequest

import (
	"github.com/gin-gonic/gin"
	handler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/orderrequest"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/middleware"
)

// RegisterPublicRoutes dibuka pengunjung tanpa login.
func RegisterPublicRoutes(r *gin.Engine, h *handler.OrderRequestHandler) {
	r.GET("/public/order-options", h.Options)
	r.POST("/public/order-requests", middleware.LimitSubmissions(), h.Submit)
}

func RegisterOrderRequestRoutes(rg *gin.RouterGroup, h *handler.OrderRequestHandler) {
	rg.GET("/order-requests", h.GetAll)
	rg.GET("/order-requests/count", h.CountNew)
	rg.GET("/order-requests/:id", h.GetByID)
	rg.POST("/order-requests/:id/accept", h.Accept)
	rg.POST("/order-requests/:id/reject", h.Reject)
	rg.POST("/order-requests/:id/contacted", h.MarkContacted)
	rg.DELETE("/order-requests/:id", h.Delete)
}
