package config

import (
	"fmt"
	"log"
	"os"

	admin "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	cashoutEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/cashout"
	withdrawalEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/withdrawal"
	client "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/client"
	commissionEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	inventoryEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/inventory"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	orderRequestEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"
	purchaseOrderEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/purchasing/purchase-order"
	siteEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/site"
	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/migration"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke database: ", err)
	}

	log.Println("Database berhasil terkoneksi!")
	err = db.AutoMigrate(
		&admin.Admin{},
		&master.MasterSize{},
		&master.MasterMaterial{},
		&master.MaterialComponent{},
		&master.MaterialComponentVariant{},
		&master.MasterSaints{},
		&master.MasterStyle{},
		&productEntity.MasterProduct{},

		&client.Client{},
		&commissionEntity.Commission{},
		&commissionEntity.CommissionItem{},
		&commissionEntity.CommissionItemMaterial{},
		&commissionEntity.CommissionPhoto{},
		&commissionEntity.CommissionProgress{},
		&commissionEntity.CommissionPayment{},
		&commissionEntity.CommissionItemStep{},
		&commissionEntity.CommissionItemUsage{},
		&commissionEntity.CommissionRevision{},
		&cashoutEntity.CashOut{},
		&withdrawalEntity.OwnerWithdrawal{},
		&purchaseOrderEntity.PurchaseOrder{},
		&purchaseOrderEntity.PurchaseOrderItem{},
		&purchaseOrderEntity.PurchaseRequest{},
		&purchaseOrderEntity.GoodsReceipt{},
		&purchaseOrderEntity.GoodsReceiptItem{},
		&inventoryEntity.StockMovement{},
		&siteEntity.SiteContent{},
		&siteEntity.SiteRevision{},
		&siteEntity.SiteMedia{},
		&orderRequestEntity.OrderRequest{},
	)
	if err != nil {
		log.Fatal("Gagal migrate: ", err)
	}

	// Isi kolom baru untuk data lama; baris baru tidak pernah NULL.
	for _, query := range []string{
		"UPDATE master_products SET is_stocked = (COALESCE(unit, '') <> '-') WHERE is_stocked IS NULL",
		"UPDATE material_component_variants SET stock_ratio = 1 WHERE stock_ratio IS NULL",
		"UPDATE commission_item_materials SET stock_ratio = 1 WHERE stock_ratio IS NULL",
	} {
		if err := db.Exec(query).Error; err != nil {
			log.Fatal("Gagal melengkapi data lama: ", err)
		}
	}

	log.Println("Migration berhasil!")

	migration.SeedAdmin(db)
	migration.SeedSizePrices(db)
	migration.SeedBackMotifPrices(db)
	migration.SeedStockRoles(db)
	migration.SeedWoodBoards(db)

	DB = db
}
