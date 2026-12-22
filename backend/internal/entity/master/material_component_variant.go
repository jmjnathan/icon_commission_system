package entity

import (
	admin "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
)

type MaterialComponentVariant struct {
	ID uint `gorm:"primaryKey" json:"id"`

	MaterialComponentID uint `json:"material_component_id"`

	Specification string `json:"specification"`

	Length    float64 `json:"length"`
	Width     float64 `json:"width"`
	Thickness float64 `json:"thickness"`

	Unit      string  `json:"unit"`
	UnitPrice float64 `json:"unit_price"`

	Remark string `json:"remark"`

	// Barang gudang yang dipotong saat bahan ini dipakai. StockRatio adalah
	// jumlah satuan gudang per satu satuan bahan (1 lembar = 0,01 pack).
	ProductID  *int                   `json:"product_id"`
	Product    *product.MasterProduct `gorm:"foreignKey:ProductID" json:"product"`
	StockRatio float64                `json:"stock_ratio"`

	MaterialComponent MaterialComponent `gorm:"foreignKey:MaterialComponentID" json:"material_component"`

	admin.BaseModel
}
