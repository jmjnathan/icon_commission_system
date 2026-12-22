package product

import "time"

type MasterProduct struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Unit        string    `json:"unit"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	IsStocked   bool      `json:"is_stocked"` // false untuk jasa/biaya seperti ongkos kirim
	MinStock    float64   `json:"min_stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
