package product

import "time"

const (
	RoleLinen      = "linen"
	RoleFlannel    = "flannel"
	RoleHook       = "hook"
	RoleGoldLeaf   = "gold_leaf"
	RoleWood       = "wood"
	RoleConsumable = "consumable" // kuas, cat, pernis, lem, gesso
)

var RoleLabels = map[string]string{
	RoleLinen:      "Kain Linen",
	RoleFlannel:    "Kain Flanel",
	RoleHook:       "Pengait",
	RoleGoldLeaf:   "Gold Leaf",
	RoleWood:       "Papan Kayu",
	RoleConsumable: "Bahan Habis Pakai",
}

func IsFabric(role string) bool { return role == RoleLinen || role == RoleFlannel }

// StockUnit adalah satuan stoknya. Gold leaf dibeli per pak tetapi distok per
// lembar.
func (p MasterProduct) StockUnit() string {
	if p.StockRole == RoleGoldLeaf {
		return "lembar"
	}
	return p.Unit
}

type MasterProduct struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Unit        string  `json:"unit"`
	Description *string `json:"description"`
	IsActive    bool    `json:"is_active"`
	IsStocked   bool    `json:"is_stocked"` // false untuk jasa/biaya seperti ongkos kirim
	MinStock    float64 `json:"min_stock"`
	// Kegunaan barang di papan kerja, salah satu konstanta Role; kosong kalau
	// stoknya tidak dipakai dari sana.
	StockRole   string  `gorm:"not null;default:''" json:"stock_role"`
	FabricWidth float64 `gorm:"not null;default:0" json:"fabric_width"` // lebar gulungan kain dalam cm
	PackSize    float64 `gorm:"not null;default:1" json:"pack_size"`    // isi per satuan beli, misalnya 100 lembar

	// Papan kayu dipilih otomatis untuk ikon dengan bahan media dan ukuran
	// yang sama. Ukurannya dalam cm.
	MaterialID  *uint   `json:"material_id"`
	BoardLength float64 `gorm:"not null;default:0" json:"board_length"`
	BoardWidth  float64 `gorm:"not null;default:0" json:"board_width"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
