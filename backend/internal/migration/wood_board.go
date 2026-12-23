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

// Contoh: "Kayu Mahoni 10 x 12" dan "Kayu Mahoni 13cm x 16cm".
var boardPattern = regexp.MustCompile(`(?i)^(kayu\s+\S+)\s+(\d+(?:\.\d+)?)\s*(?:cm)?\s*x\s*(\d+(?:\.\d+)?)\s*(?:cm)?$`)

// SeedWoodBoards mengenali papan kayu yang sudah ada dari namanya. Berhenti
// begitu ada satu papan yang sudah diatur.
func SeedWoodBoards(db *gorm.DB) {
	err := db.Transaction(func(tx *gorm.DB) error {
		var configured int64
		if err := tx.Model(&product.MasterProduct{}).
			Where("stock_role = ?", product.RoleWood).Count(&configured).Error; err != nil || configured > 0 {
			return err
		}

		var products []product.MasterProduct
		if err := tx.Where("stock_role = '' AND is_stocked").Order("id ASC").Find(&products).Error; err != nil {
			return err
		}
		var materials []master.MasterMaterial
		if err := tx.Order("id ASC").Find(&materials).Error; err != nil {
			return err
		}

		for _, p := range products {
			match := boardPattern.FindStringSubmatch(strings.TrimSpace(p.Name))
			if match == nil {
				continue
			}

			var found []uint
			for _, m := range materials {
				if strings.HasPrefix(strings.ToLower(m.Name)+" ", strings.ToLower(match[1])+" ") {
					found = append(found, m.ID)
				}
			}
			if len(found) != 1 {
				continue // tidak ada atau meragukan, biar admin yang memilih
			}

			length, _ := strconv.ParseFloat(match[2], 64)
			width, _ := strconv.ParseFloat(match[3], 64)
			if err := tx.Model(&p).Updates(map[string]any{
				"stock_role":   product.RoleWood,
				"material_id":  found[0],
				"board_length": length,
				"board_width":  width,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal("Gagal menyiapkan papan kayu: ", err)
	}
}
