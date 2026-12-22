package migration

import (
	"log"
	"regexp"
	"strconv"
	"strings"

	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	product "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	"gorm.io/gorm"
)

// Motif belakang Rp15.000 dikali tingkat ukurannya: Small ke bawah 1x, Medium
// 2x, 6R 3x, sampai Iconostasis 7x.
const backMotifBase = 15000

var backMotifMultipliers = map[string]float64{
	"6x7": 1, "10x12": 1, "13x16": 2, "15x20": 3, "20x25": 4, "23x30": 5, "35x45": 6, "40x60": 7,
}

// SeedBackMotifPrices mengisi harga motif sekali saja; selanjutnya diatur lewat
// menu Ukuran.
func SeedBackMotifPrices(db *gorm.DB) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var sizes []master.MasterSize
		if err := tx.Find(&sizes).Error; err != nil {
			return err
		}
		for _, size := range sizes {
			if size.BackMotifPrice != nil {
				return nil
			}
		}
		for _, size := range sizes {
			multiplier := backMotifMultipliers[strings.ToLower(strings.ReplaceAll(size.Size, " ", ""))]
			if multiplier == 0 || size.BasePrice <= 0 {
				continue
			}
			if err := tx.Model(&size).Update("back_motif_price", backMotifBase*multiplier).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal("Gagal mengisi harga motif belakang: ", err)
	}
}

var (
	packPattern       = regexp.MustCompile(`(?i)\((\d+)\s*(?:pcs|lembar)\)`)
	consumablePattern = regexp.MustCompile(`(?i)^(kuas|cat|pernis|varnish|lem|gesso)\b`)
)

// SeedStockRoles mengenali gold leaf dan bahan habis pakai yang sudah ada, lalu
// menambah kain linen, kain flanel, dan pengait. Hanya jalan sekali.
func SeedStockRoles(db *gorm.DB) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var products []product.MasterProduct
		if err := tx.Order("id ASC").Find(&products).Error; err != nil {
			return err
		}
		for _, p := range products {
			if p.StockRole != "" {
				return nil
			}
		}

		for _, p := range products {
			changes := map[string]any{}
			if strings.Contains(strings.ToLower(p.Name), "gold leaf") {
				// Stok yang sudah tercatat per pak tidak boleh berubah arti
				// menjadi lembar.
				var moved int64
				if err := tx.Table("stock_movements").Where("product_id = ?", p.ID).Count(&moved).Error; err != nil {
					return err
				}
				if moved > 0 {
					continue
				}
				changes["stock_role"] = product.RoleGoldLeaf
				if match := packPattern.FindStringSubmatch(p.Name); match != nil {
					if size, _ := strconv.ParseFloat(match[1], 64); size > 0 {
						changes["pack_size"] = size
					}
				}
			} else if consumablePattern.MatchString(p.Name) {
				changes["stock_role"] = product.RoleConsumable
			}
			if len(changes) == 0 || !p.IsStocked {
				continue
			}
			if err := tx.Model(&p).Updates(changes).Error; err != nil {
				return err
			}
		}

		return tx.Create(&[]product.MasterProduct{
			{Name: "Kain Linen", Unit: "meter", IsActive: true, IsStocked: true, StockRole: product.RoleLinen, FabricWidth: 100, PackSize: 1},
			{Name: "Kain Flanel", Unit: "meter", IsActive: true, IsStocked: true, StockRole: product.RoleFlannel, FabricWidth: 100, PackSize: 1},
			{Name: "Pengait", Unit: "pcs", IsActive: true, IsStocked: true, StockRole: product.RoleHook, PackSize: 1},
		}).Error
	})
	if err != nil {
		log.Fatal("Gagal menyiapkan barang papan kerja: ", err)
	}
}
