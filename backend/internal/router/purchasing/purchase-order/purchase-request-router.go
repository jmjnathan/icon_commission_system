package purchase_order

import (
	"github.com/gin-gonic/gin"

	purchaseOrderHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/purchasing/purchase-order"
)

func RegisterPurchaseRequestRoutes(rg *gin.RouterGroup, h *purchaseOrderHandler.PurchaseRequestHandler) {
	rg.GET("/purchase-requests", h.GetAll)
	rg.PATCH("/purchase-requests/:id", h.Link)
	rg.POST("/purchase-requests/:id/reject", h.Reject)
}

// RegisterPainterRoutes berisi pengajuan barang oleh pelukis.
func RegisterPainterRoutes(rg *gin.RouterGroup, h *purchaseOrderHandler.PurchaseRequestHandler) {
	rg.GET("/painter/purchase-requests", h.GetForPainter)
	rg.POST("/painter/purchase-requests", h.Create)
	rg.DELETE("/painter/purchase-requests/:id", h.DeleteOwn)
}
