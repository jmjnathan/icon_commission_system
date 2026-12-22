package entity

import (
	adminsistrator "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
)

type MasterSize struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `json:"name"`
	Size string `json:"size"` // panjang x lebar dalam cm, misalnya 15x20

	BasePrice float64 `gorm:"not null;default:0" json:"base_price"` // 0 berarti belum diisi

	// Harga tambahan; NULL berarti tidak tersedia untuk ukuran ini.
	GoldLeafPrice     *float64 `json:"gold_leaf_price"`
	RaisedBorderPrice *float64 `json:"raised_border_price"`
	BackMotifPrice    *float64 `json:"back_motif_price"` // motif di sisi belakang

	adminsistrator.BaseModel
}
