package purchase_order

import "time"

type CreatePurchaseRequest struct {
	ProductID *int    `json:"product_id" binding:"omitempty,gt=0"`
	ItemName  string  `json:"item_name" binding:"max=100"` // dipakai kalau product_id kosong
	Quantity  float64 `json:"quantity" binding:"required,gt=0,lte=100000"`
	Note      string  `json:"note" binding:"max=300"`
}

type LinkPurchaseRequest struct {
	ProductID int `json:"product_id" binding:"required,gt=0"`
}

type RejectPurchaseRequest struct {
	Reason string `json:"reason" binding:"required,max=300"`
}

type PurchaseRequestResponse struct {
	ID              uint      `json:"id"`
	ProductID       *int      `json:"product_id"`
	ItemName        string    `json:"item_name"`
	Quantity        float64   `json:"quantity"`
	Unit            string    `json:"unit"`
	PackSize        float64   `json:"pack_size"`
	Stock           float64   `json:"stock"`
	StockUnit       string    `json:"stock_unit"`
	Note            string    `json:"note"`
	Status          string    `json:"status"` // pending, rejected, atau status PO-nya
	RejectReason    string    `json:"reject_reason"`
	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`

	// Hanya untuk admin.
	PurchaseOrderID *int     `json:"purchase_order_id,omitempty"`
	DocumentNo      string   `json:"document_no,omitempty"`
	LastPrice       *float64 `json:"last_price,omitempty"` // harga beli terakhir
}
