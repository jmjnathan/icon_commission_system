package orderrequest

import (
	"time"

	commission "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
)

const (
	StatusNew      = "new"
	StatusAccepted = "accepted"
	StatusRejected = "rejected"
)

// OrderRequest adalah isian form pemesanan dari situs. Baru menjadi pesanan
// (Commission) setelah diperiksa admin.
type OrderRequest struct {
	ID      uint   `gorm:"primaryKey" json:"id"`
	Name    string `gorm:"not null" json:"name"`
	Phone   string `gorm:"not null" json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`
	City    string `json:"city"`
	Country string `json:"country"`

	Items    []Item     `gorm:"serializer:json;type:text;not null" json:"items"`
	Photos   []string   `gorm:"serializer:json;type:text;not null" json:"photos"`
	Deadline *time.Time `json:"deadline"` // keinginan client, boleh kosong
	Notes    string     `json:"notes"`

	Status       string `gorm:"not null;default:new;index" json:"status"`
	RejectReason string `json:"reject_reason"`

	CommissionID *uint                  `json:"commission_id"`
	Commission   *commission.Commission `gorm:"foreignKey:CommissionID;constraint:-" json:"commission"`

	ContactedAt       *time.Time `json:"contacted_at"` // chat konfirmasi dibuka
	ProcessedUsername string     `json:"processed_username"`
	ProcessedAt       *time.Time `json:"processed_at"`
	CreatedAt         time.Time  `json:"created_at"`
}

// Item menyimpan nama pilihannya juga, supaya tetap terbaca kalau data
// masternya berubah. ID kosong berarti client belum tahu atau menulis sendiri.
type Item struct {
	Subject      string  `json:"subject"`
	SaintID      *uint   `json:"saint_id"`
	SizeID       *uint   `json:"size_id"`
	SizeName     string  `json:"size_name"`
	CustomLength float64 `json:"custom_length"`
	CustomWidth  float64 `json:"custom_width"`
	MaterialID   *uint   `json:"material_id"`
	MaterialName string  `json:"material_name"`
	StyleID      *uint   `json:"style_id"`
	StyleName    string  `json:"style_name"`
	GoldLeaf     bool    `json:"gold_leaf"`
	RaisedBorder bool    `json:"raised_border"`
	Hook         bool    `json:"hook"`
	BackCover    string  `json:"back_cover"`
	Notes        string  `json:"notes"`
}
