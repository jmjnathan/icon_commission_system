package purchase_order

import (
	"github.com/gin-gonic/gin"

	purchaseOrderHandler "github.com/nathanchristiawan02/icon-commission-system-backend/internal/handler/purchasing/purchase-order"
)

func RegisterPurchaseOrderRoutes(
	router *gin.RouterGroup,
	handler *purchaseOrderHandler.PurchaseOrderHandler,
) {

	router.GET("/goods-receipts", handler.GetReceipts)

	purchaseOrder := router.Group("/purchase-order")

	{
		purchaseOrder.GET("", handler.GetAll)

		purchaseOrder.GET("/:id", handler.GetByID)

		purchaseOrder.GET("/:id/items", handler.GetItems)

		purchaseOrder.POST("", handler.Create)

		purchaseOrder.PUT("/:id", handler.Update)

		// Submit Draft → Ordered
		purchaseOrder.POST("/:id/submit", handler.Submit)

		purchaseOrder.POST("/:id/payment", handler.Pay)
		purchaseOrder.POST("/:id/receipts", handler.Receive)
		purchaseOrder.POST("/:id/close", handler.Close)
		purchaseOrder.POST("/:id/cancel", handler.Cancel)

		purchaseOrder.DELETE("/:id", handler.Delete)
	}
}
