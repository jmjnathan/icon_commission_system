package migration

import (
	"log"
	"strings"

	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	"gorm.io/gorm"
)

func price(value float64) *float64 { return &value }

var standardSizes = []master.MasterSize{
	{Name: "Extra Small", Size: "6x7", BasePrice: 150000, GoldLeafPrice: price(10000)},
	{Name: "Small", Size: "10x12", BasePrice: 300000, GoldLeafPrice: price(10000)},
	{Name: "Medium", Size: "13x16", BasePrice: 425000, GoldLeafPrice: price(25000), RaisedBorderPrice: price(10000)},
	{Name: "6R", Size: "15x20", BasePrice: 550000, GoldLeafPrice: price(25000), RaisedBorderPrice: price(20000)},
	{Name: "8R", Size: "20x25", BasePrice: 750000, GoldLeafPrice: price(50000), RaisedBorderPrice: price(30000)},
	{Name: "Large", Size: "23x30", BasePrice: 950000, GoldLeafPrice: price(50000), RaisedBorderPrice: price(30000)},
	{Name: "Extra Large", Size: "35x45", BasePrice: 1250000, GoldLeafPrice: price(50000), RaisedBorderPrice: price(40000)},
	{Name: "Iconostasis Size", Size: "40x60", BasePrice: 1600000, GoldLeafPrice: price(100000), RaisedBorderPrice: price(60000)},
}

// SeedSizePrices mengisi daftar harga sekali saja. Setelah ada harga, daftarnya
// diatur lewat menu Ukuran dan tidak pernah ditimpa dari sini.
func SeedSizePrices(db *gorm.DB) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var sizes []master.MasterSize
		if err := tx.Order("id ASC").Find(&sizes).Error; err != nil {
			return err
		}

		byDimension := map[string]master.MasterSize{}
		for _, size := range sizes {
			if size.BasePrice > 0 {
				return nil
			}
			if strings.EqualFold(size.Status, "active") {
				byDimension[strings.ToLower(strings.ReplaceAll(size.Size, " ", ""))] = size
			}
		}

		for _, standard := range standardSizes {
			size, exists := byDimension[standard.Size]
			if !exists {
				size = standard
				size.BaseModel = shared.BaseModel{
					Status:          "active",
					CreatedUsername: "system",
					UpdatedUsername: "system",
				}
			}
			size.BasePrice = standard.BasePrice
			size.GoldLeafPrice = standard.GoldLeafPrice
			size.RaisedBorderPrice = standard.RaisedBorderPrice

			if err := tx.Save(&size).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal("Gagal mengisi harga ukuran: ", err)
	}
}
