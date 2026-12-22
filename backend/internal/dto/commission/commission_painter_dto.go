package commission

import (
	"time"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
)

// PainterOrderResponse sengaja tanpa harga, pembayaran, dan kontak client.
type PainterOrderResponse struct {
	ID         uint          `json:"id"`
	ClientName string        `json:"client_name"`
	Status     string        `json:"status"`
	Deadline   time.Time     `json:"deadline"`
	Notes      string        `json:"notes"`
	Items      []PainterItem `json:"items"`
	PhotoURLs  []string      `json:"photo_urls"`

	Revisions []PainterRevision `json:"revisions"`

	// Belum bisa dimulai karena DP-nya belum dicatat admin.
	WaitingPayment bool `json:"waiting_payment"`
	// Belum ada kartu yang dikerjakan di semua ikonnya, jadi pelukis masih bisa
	// membatalkan mulainya.
	IsUntouched bool `json:"is_untouched"`
}

type PainterItem struct {
	ID       uint   `json:"id"`
	Saint    string `json:"saint"`
	Size     string `json:"size"`
	Material string `json:"material"`
	Style    string `json:"style"`
	Notes    string `json:"notes"`

	GoldLeaf     bool `json:"gold_leaf"`
	RaisedBorder bool `json:"raised_border"`

	BackCover string                       `json:"back_cover"`
	Hook      bool                         `json:"hook"`
	Painter   string                       `json:"painter"` // kosong berarti belum dibagi
	Steps     []entity.CommissionItemStep  `json:"steps"`
	Usages    []entity.CommissionItemUsage `json:"usages"`
}

type PainterRevision struct {
	ID        uint       `json:"id"`
	Number    int        `json:"number"`
	ItemID    uint       `json:"item_id"`
	Comment   string     `json:"comment"`
	NeedsFee  bool       `json:"needs_fee"` // berbayar, tetapi biayanya belum ditentukan admin
	DoneAt    *time.Time `json:"done_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type AssignPainterRequest struct {
	Painter string `json:"painter"` // kosong untuk melepas
}

type MoveStepRequest struct {
	Status string `json:"status" binding:"required,oneof=todo in_progress done"`
}

type GoldLeafRequest struct {
	ProductID int     `json:"product_id" binding:"required,gt=0"`
	Sheets    float64 `json:"sheets" binding:"required,gt=0,lte=10000"`
}

// RevisionRequest dikirim client dari link pantau.
type RevisionRequest struct {
	ItemID     uint   `json:"item_id" binding:"required"`
	Comment    string `json:"comment" binding:"required,max=1000"`
	AcceptPaid bool   `json:"accept_paid"` // client setuju revisi ini berbayar
}

// ApproveRequest dikirim client kalau tidak ada yang perlu direvisi.
type ApproveRequest struct {
	ItemID uint `json:"item_id" binding:"required"`
}

type RevisionFeeRequest struct {
	Fee *float64 `json:"fee" binding:"required,gte=0"`
}
