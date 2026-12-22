package commission

import (
	"strconv"

	masterTrx "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	"gorm.io/gorm"
)

type CommissionItem struct {
	ID                         uint                     `gorm:"primaryKey" json:"id"`
	CommissionID               uint                     `json:"commission_id"`
	SaintID                    uint                     `json:"saint_id"`
	Saint                      masterTrx.MasterSaints   `json:"saint" gorm:"foreignKey:SaintID"`
	SizeID                     *uint                    `json:"size_id"` // NULL berarti ukuran custom
	Size                       masterTrx.MasterSize     `json:"size" gorm:"foreignKey:SizeID"`
	MaterialID                 uint                     `json:"material_id"`
	Material                   masterTrx.MasterMaterial `json:"material" gorm:"foreignKey:MaterialID"`
	MaterialComponentVariantID uint                     `json:"material_component_variant_id"`
	MaterialQuantity           float64                  `json:"material_quantity"`
	MaterialUnitPrice          float64                  `json:"material_unit_price"`
	MaterialCost               float64                  `json:"material_cost"`
	StyleID                    uint                     `json:"style_id"`
	Style                      masterTrx.MasterStyle    `json:"style" gorm:"foreignKey:StyleID"`
	Price                      float64                  `json:"price"`
	Notes                      string                   `json:"notes"`

	// Dalam cm, hanya untuk ukuran custom.
	CustomLength float64 `gorm:"not null;default:0" json:"custom_length"`
	CustomWidth  float64 `gorm:"not null;default:0" json:"custom_width"`

	// Harganya sudah termasuk di Price.
	GoldLeaf     bool `gorm:"not null;default:false" json:"gold_leaf"`
	RaisedBorder bool `gorm:"not null;default:false" json:"raised_border"`

	Hook bool `gorm:"not null;default:false" json:"hook"` // pengait gantungan

	// "flannel", "plain" (cat polos), atau "motif"; kosong untuk pesanan lama.
	// Biaya motif sudah termasuk di Price.
	BackCover string `gorm:"not null;default:''" json:"back_cover"`

	// Bagian dari Price saat pesanan disimpan, untuk rincian invoice. NULL
	// berarti tidak dipilih, atau pesanan dari sebelum rinciannya dicatat.
	GoldLeafPrice     *float64 `json:"gold_leaf_price"`
	RaisedBorderPrice *float64 `json:"raised_border_price"`
	BackMotifPrice    *float64 `json:"back_motif_price"`

	// Pelukis yang mengerjakan ikon ini; kosong berarti belum dibagi.
	PainterUsername string `gorm:"not null;default:''" json:"painter_username"`

	// Hanya kartu yang sudah pernah digeser di papan kerja.
	Steps  []CommissionItemStep  `json:"steps" gorm:"foreignKey:CommissionItemID;constraint:-"`
	Usages []CommissionItemUsage `json:"usages" gorm:"foreignKey:CommissionItemID;constraint:-"`

	// constraint:- supaya AutoMigrate tidak gagal di database lama yang
	// mungkin punya bahan yatim dari item yang sudah terhapus.
	Materials []CommissionItemMaterial `json:"materials" gorm:"foreignKey:CommissionItemID;constraint:-"`
}

// AfterFind mengisi Size untuk ukuran custom, supaya semua halaman bisa
// menampilkannya seperti ukuran dari master.
func (i *CommissionItem) AfterFind(*gorm.DB) error {
	if i.SizeID == nil && i.CustomLength > 0 {
		i.Size.Name = "Custom"
		i.Size.Size = strconv.FormatFloat(i.CustomLength, 'f', -1, 64) +
			"x" + strconv.FormatFloat(i.CustomWidth, 'f', -1, 64)
	}
	return nil
}
