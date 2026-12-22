package commission

import "time"

type CommissionShippingRequest struct {
	Courier        string `json:"courier" binding:"max=50"`
	TrackingNumber string `json:"tracking_number" binding:"max=60"`
}

// PublicTrackingResponse dibuka client lewat link tanpa login. Harga, kontak,
// dan catatan internal sengaja tidak ada di sini.
type PublicTrackingResponse struct {
	ID             uint                     `json:"id"`
	ClientName     string                   `json:"client_name"`
	Status         string                   `json:"status"`
	OrderDate      time.Time                `json:"order_date"`
	Deadline       time.Time                `json:"deadline"`
	Items          []PublicTrackingItem     `json:"items"`
	Progress       []PublicTrackingProgress `json:"progress"`
	Revisions      []PublicTrackingRevision `json:"revisions"`
	FreeRevisions  int                      `json:"free_revisions"`
	Courier        string                   `json:"courier"`
	TrackingNumber string                   `json:"tracking_number"`
	ShippedAt      *time.Time               `json:"shipped_at"`
}

type PublicTrackingItem struct {
	ID    uint   `json:"id"`
	Saint string `json:"saint"`
	Size  string `json:"size"`
	Style string `json:"style"`

	Steps     []PublicTrackingStep `json:"steps"`
	CanRevise bool                 `json:"can_revise"`
}

type PublicTrackingProgress struct {
	ID        uint      `json:"id"`
	Stage     string    `json:"stage"`
	FileURL   string    `json:"file_url"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type PublicTrackingStep struct {
	Step   string `json:"step"`
	Status string `json:"status"`
}

type PublicTrackingRevision struct {
	ItemID    uint      `json:"item_id"`
	Comment   string    `json:"comment"`
	Paid      bool      `json:"paid"`
	Fee       *float64  `json:"fee"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}
