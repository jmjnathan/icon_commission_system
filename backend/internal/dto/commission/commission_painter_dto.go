package commission

import "time"

// PainterOrderResponse sengaja tanpa harga, pembayaran, dan kontak client.
type PainterOrderResponse struct {
	ID         uint          `json:"id"`
	ClientName string        `json:"client_name"`
	Deadline   time.Time     `json:"deadline"`
	Notes      string        `json:"notes"`
	Items      []PainterItem `json:"items"`
	PhotoURLs  []string      `json:"photo_urls"`
}

type PainterItem struct {
	Saint    string `json:"saint"`
	Size     string `json:"size"`
	Material string `json:"material"`
	Style    string `json:"style"`
	Notes    string `json:"notes"`

	GoldLeaf     bool `json:"gold_leaf"`
	RaisedBorder bool `json:"raised_border"`
}
