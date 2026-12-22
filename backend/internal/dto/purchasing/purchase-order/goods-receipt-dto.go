package purchase_order

type GoodsReceiptItemRequest struct {
	PurchaseOrderItemID int     `json:"purchase_order_item_id" binding:"required"`
	Quantity            float64 `json:"quantity" binding:"required,gt=0"`
}

type GoodsReceiptRequest struct {
	ReceivedDate string                    `json:"received_date" binding:"required"`
	Remark       string                    `json:"remark"`
	Items        []GoodsReceiptItemRequest `json:"items" binding:"required,min=1,dive"`
}

type PurchaseOrderPaymentRequest struct {
	PaymentDate   string `json:"payment_date" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

// Payment kosong berarti dokumen di-submit tanpa dicatat ke kas keluar.
type SubmitPurchaseOrderRequest struct {
	Payment *PurchaseOrderPaymentRequest `json:"payment"`
}
