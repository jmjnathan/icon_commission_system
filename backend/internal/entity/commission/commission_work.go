package commission

import "time"

// CommissionItemStep menyimpan posisi satu kartu di papan kerja. Kartu yang
// belum pernah digeser tidak punya baris di sini, artinya masih To Do.
type CommissionItemStep struct {
	ID               uint      `gorm:"primaryKey" json:"-"`
	CommissionItemID uint      `gorm:"not null;uniqueIndex:idx_item_step" json:"-"`
	Step             string    `gorm:"not null;uniqueIndex:idx_item_step" json:"step"`
	Status           string    `gorm:"not null" json:"status"`
	UpdatedUsername  string    `json:"updated_username"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// CommissionItemUsage adalah bahan yang dipakai di papan kerja: papan kayu, linen,
// flanel, dan pengait dihitung otomatis, gold leaf diisi pelukis.
type CommissionItemUsage struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CommissionItemID uint      `gorm:"not null;index" json:"commission_item_id"`
	Step             string    `gorm:"not null" json:"step"`
	ProductID        int       `gorm:"not null" json:"product_id"`
	ProductName      string    `gorm:"not null" json:"product_name"`
	Unit             string    `gorm:"not null" json:"unit"`
	Quantity         float64   `gorm:"not null" json:"quantity"`
	CreatedUsername  string    `json:"created_username"`
	CreatedAt        time.Time `json:"created_at"`
}

// CommissionRevision adalah permintaan revisi yang ditulis client lewat link.
type CommissionRevision struct {
	ID               uint   `gorm:"primaryKey" json:"id"`
	CommissionID     uint   `gorm:"not null;index" json:"commission_id"`
	CommissionItemID uint   `gorm:"not null" json:"commission_item_id"`
	Comment          string `gorm:"not null" json:"comment"`

	// Paid berarti sudah di luar jatah gratis. Fee NULL berarti biayanya belum
	// ditentukan admin.
	Paid bool     `gorm:"not null;default:false" json:"paid"`
	Fee  *float64 `json:"fee"`

	DoneAt       *time.Time `json:"done_at"`
	DoneUsername string     `json:"done_username"`
	CreatedAt    time.Time  `json:"created_at"`
}
