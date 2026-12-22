package commission

import (
	"time"

	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	clientEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/client"
)

type Commission struct {
	ID            uint                `gorm:"primaryKey" json:"id"`
	ClientID      uint                `json:"client_id"`
	Client        clientEntity.Client `json:"client" gorm:"foreignKey:ClientID"`
	OrderDate     time.Time           `json:"order_date"`
	Deadline      time.Time           `json:"deadline"`
	Notes         string              `json:"notes"`
	Status        string              `gorm:"default:pending" json:"status"`
	Subtotal      float64             `json:"subtotal"`                               // total harga item sebelum diskon
	DiscountType  string              `json:"discount_type"`                          // "percent" atau "fixed"
	DiscountValue float64             `json:"discount_value"`                         // nilai diskon (misal 10 untuk 10%, atau 50000 untuk potongan tetap)
	RevisionFee   float64             `gorm:"not null;default:0" json:"revision_fee"` // total biaya revisi di luar jatah gratis
	TotalPrice    float64             `json:"total_price"`                            // subtotal - diskon + biaya revisi
	PaymentStatus string              `gorm:"default:unpaid" json:"payment_status"`   // unpaid, partial, paid
	Items         []CommissionItem    `json:"items" gorm:"foreignKey:CommissionID"`
	Photos        []CommissionPhoto   `json:"photos" gorm:"foreignKey:CommissionID"`
	Payments      []CommissionPayment `json:"payments" gorm:"foreignKey:CommissionID"`

	Revisions []CommissionRevision `json:"revisions" gorm:"foreignKey:CommissionID;constraint:-"`

	Courier        string     `json:"courier"`
	TrackingNumber string     `json:"tracking_number"`
	ShippedAt      *time.Time `json:"shipped_at"`

	// Kunci link pantau untuk client; NULL berarti link tidak aktif.
	ShareToken *string `gorm:"uniqueIndex" json:"share_token"`

	shared.BaseModel
}
