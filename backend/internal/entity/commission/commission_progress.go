package commission

import "time"

// CommissionProgress adalah foto tahap pengerjaan. Terpisah dari
// CommissionPhoto, yang isinya foto referensi dari client.
type CommissionProgress struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	CommissionID    uint      `gorm:"not null;index" json:"commission_id"`
	Stage           string    `gorm:"not null" json:"stage"`
	FileURL         string    `gorm:"not null" json:"file_url"`
	Note            string    `json:"note"`
	CreatedUsername string    `json:"created_username"`
	CreatedAt       time.Time `json:"created_at"`
}
