package purchase_order

import "time"

type GoodsReceipt struct {
	ID              uint               `gorm:"primaryKey" json:"id"`
	DocumentNo      string             `json:"document_no"`
	PurchaseOrderID int                `gorm:"not null;index" json:"purchase_order_id"`
	PurchaseOrder   PurchaseOrder      `gorm:"foreignKey:PurchaseOrderID" json:"purchase_order"`
	ReceivedDate    time.Time          `json:"received_date"`
	Remark          string             `json:"remark"`
	Items           []GoodsReceiptItem `gorm:"foreignKey:GoodsReceiptID" json:"items"`
	CreatedUsername string             `json:"created_username"`
	CreatedAt       time.Time          `json:"created_at"`
}

type GoodsReceiptItem struct {
	ID                  uint    `gorm:"primaryKey" json:"id"`
	GoodsReceiptID      uint    `gorm:"not null;index" json:"goods_receipt_id"`
	PurchaseOrderItemID int     `gorm:"not null;index" json:"purchase_order_item_id"`
	ProductID           int     `gorm:"not null" json:"product_id"`
	ProductName         string  `json:"product_name"`
	Quantity            float64 `gorm:"not null" json:"quantity"`

	// Isi per satuan beli saat diterima, untuk menghitung tambahan stoknya.
	PackSize float64 `gorm:"-" json:"-"`
}
