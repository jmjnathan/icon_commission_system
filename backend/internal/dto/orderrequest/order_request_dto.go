package orderrequest

import entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"

type SubmitRequest struct {
	Name     string        `json:"name"`
	Phone    string        `json:"phone"`
	Email    string        `json:"email"`
	Address  string        `json:"address"`
	City     string        `json:"city"`
	Country  string        `json:"country"`
	Items    []entity.Item `json:"items"`
	Deadline string        `json:"deadline"`
	Notes    string        `json:"notes"`

	// Kolom jebakan yang tidak terlihat orang; hanya bot yang mengisinya.
	Website string `json:"website"`
}

type RejectRequest struct {
	Reason string `json:"reason" binding:"max=300"`
}

type Option struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type SizeOption struct {
	Option
	Size         string `json:"size"`
	GoldLeaf     bool   `json:"gold_leaf"`
	RaisedBorder bool   `json:"raised_border"`
	BackMotif    bool   `json:"back_motif"`
}

// Options dibaca pengunjung, jadi hanya nama pilihan tanpa harga.
type Options struct {
	Subjects  []Option     `json:"subjects"`
	Sizes     []SizeOption `json:"sizes"`
	Materials []Option     `json:"materials"`
	Styles    []Option     `json:"styles"`
}

type Detail struct {
	entity.OrderRequest
	MatchedClientID *uint `json:"matched_client_id"` // client lama dengan nomor yang sama
}
