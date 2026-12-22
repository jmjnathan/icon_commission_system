package commission

type CommissionItemRequest struct {
	// ID item lama saat mengedit, supaya papan kerjanya tidak terulang dari awal.
	ID      uint `json:"id"`
	SaintID uint `json:"saint_id" binding:"required"`
	// Hanya dipakai saat menerima permintaan dari website: SaintID 0 dengan nama
	// ini berarti tokohnya belum ada di Master Data.
	SaintName  string  `json:"saint_name"`
	SizeID     *uint   `json:"size_id"` // kosong berarti ukuran custom
	MaterialID uint    `json:"material_id" binding:"required"`
	StyleID    uint    `json:"style_id" binding:"required"`
	Price      float64 `json:"price" binding:"required,gt=0"`
	Notes      string  `json:"notes"`

	CustomLength float64 `json:"custom_length"`
	CustomWidth  float64 `json:"custom_width"`
	GoldLeaf     bool    `json:"gold_leaf"`
	RaisedBorder bool    `json:"raised_border"`
	Hook         bool    `json:"hook"`
	BackCover    string  `json:"back_cover" binding:"omitempty,oneof=flannel plain motif"`

	// Rincian harga tambahan yang sudah termasuk di Price.
	GoldLeafPrice     *float64 `json:"gold_leaf_price" binding:"omitempty,gte=0"`
	RaisedBorderPrice *float64 `json:"raised_border_price" binding:"omitempty,gte=0"`
	BackMotifPrice    *float64 `json:"back_motif_price" binding:"omitempty,gte=0"`

	// Hanya untuk ikon baru. Ikon lama dipindahkan lewat papan kerja, supaya
	// form edit yang terlanjur terbuka tidak menimpa pembagian terbaru.
	Painter string `json:"painter"`

	Materials []CommissionItemMaterialRequest `json:"materials" binding:"dive"`
}

type CommissionRequest struct {
	ClientID      uint                    `json:"client_id" binding:"required"`
	Deadline      string                  `json:"deadline" binding:"required"`
	Notes         string                  `json:"notes"`
	Items         []CommissionItemRequest `json:"items" binding:"required,min=1,dive"`
	PhotoUrls     []string                `json:"photo_urls"`
	DiscountType  string                  `json:"discount_type" binding:"omitempty,oneof=percent fixed"` // opsional
	DiscountValue float64                 `json:"discount_value" binding:"gte=0"`                        // opsional
}

type CommissionPaymentRequest struct {
	Amount      float64 `json:"amount" binding:"required,gt=0"`
	PaymentType string  `json:"payment_type" binding:"required,oneof=dp cicilan pelunasan"`
	Method      string  `json:"method" binding:"required"`
	Notes       string  `json:"notes"`

	// Tanggal uang diterima; kosong berarti hari ini.
	PaidAt string `json:"paid_at" binding:"omitempty,datetime=2006-01-02"`
}

type CommissionStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending in_progress completed delivered cancelled"`

	// Hanya dipakai saat membatalkan; kosong berarti bahan dikembalikan.
	ReturnMaterials *bool `json:"return_materials"`
}
