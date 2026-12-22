package purchase_order

import "time"

// PurchaseRequest adalah permintaan pembelian barang dari pelukis. Selama
// PurchaseOrderID dan RejectedAt kosong, permintaannya masih menunggu admin;
// setelah masuk PO, kemajuannya mengikuti status PO itu.
type PurchaseRequest struct {
	ID uint `gorm:"primaryKey" json:"id"`

	// ProductID NULL berarti barangnya belum ada di Master Data; namanya
	// ditulis sendiri oleh pelukis di ItemName.
	ProductID *int    `gorm:"index" json:"product_id"`
	ItemName  string  `gorm:"not null" json:"item_name"`
	Quantity  float64 `gorm:"not null" json:"quantity"`
	Note      string  `json:"note"`

	PurchaseOrderID *int       `gorm:"index" json:"purchase_order_id"`
	RejectedAt      *time.Time `json:"rejected_at"`
	RejectReason    string     `json:"reject_reason"`

	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`
}
