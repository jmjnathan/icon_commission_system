package inventory

import "time"

const (
	TypeReceive    = "receive"
	TypeUsage      = "usage"
	TypeReturn     = "return"
	TypeAdjustment = "adjustment"

	// Bahan habis pakai yang dikurangi manual oleh pelukis.
	TypeConsumption = "consumption"
)

// StockMovement adalah catatan keluar-masuk barang. Stok sebuah produk selalu
// dihitung dari jumlah Quantity-nya, jadi baris di sini tidak pernah diubah.
type StockMovement struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ProductID       int       `gorm:"not null;index" json:"product_id"`
	Type            string    `gorm:"not null" json:"type"`
	Quantity        float64   `gorm:"not null" json:"quantity"` // positif = masuk, negatif = keluar
	GoodsReceiptID  *uint     `gorm:"index" json:"goods_receipt_id"`
	CommissionID    *uint     `gorm:"index" json:"commission_id"`
	Note            string    `json:"note"`
	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`
}
