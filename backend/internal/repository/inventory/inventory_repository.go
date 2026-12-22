package inventory

import (
	"errors"
	"fmt"
	"math"
	"sort"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/inventory"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/inventory"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Selisih di bawah ini dianggap nol supaya pembulatan float tidak jadi mutasi.
const epsilon = 1e-6

type InventoryRepository interface {
	FindStock() ([]dto.StockResponse, error)
	FindMovements(productID int) ([]entity.StockMovement, error)
	Adjust(productID int, actual float64, note, username string) error
	Use(productID int, quantity float64, note, username string) error
}

type inventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) InventoryRepository {
	return &inventoryRepository{db: db}
}

func (r *inventoryRepository) FindStock() ([]dto.StockResponse, error) {
	stocks := []dto.StockResponse{}

	err := r.db.Raw(`
		SELECT p.id AS product_id, p.name, p.stock_role,
			p.unit AS purchase_unit, p.pack_size, p.is_active,
			CASE WHEN p.stock_role = 'gold_leaf' THEN 'lembar' ELSE p.unit END AS unit,
			COALESCE(p.min_stock, 0) AS min_stock,
			COALESCE(SUM(m.quantity), 0) AS stock
		FROM master_products p
		LEFT JOIN stock_movements m ON m.product_id = p.id
		WHERE p.is_stocked
		GROUP BY p.id
		HAVING p.is_active OR COALESCE(SUM(m.quantity), 0) <> 0
		ORDER BY p.name`).Scan(&stocks).Error

	return stocks, err
}

func (r *inventoryRepository) FindMovements(productID int) ([]entity.StockMovement, error) {
	movements := []entity.StockMovement{}

	err := r.db.Where("product_id = ?", productID).
		Order("id DESC").
		Find(&movements).Error

	return movements, err
}

func (r *inventoryRepository) Adjust(productID int, actual float64, note, username string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		product, stock, err := lockProduct(tx, productID)
		if err != nil {
			return err
		}

		if !product.IsStocked {
			return fmt.Errorf("%s bukan barang stok", product.Name)
		}

		delta := round(actual - stock)
		if math.Abs(delta) < epsilon {
			return errors.New("jumlah sama dengan stok saat ini")
		}

		return tx.Create(&entity.StockMovement{
			ProductID:       productID,
			Type:            entity.TypeAdjustment,
			Quantity:        delta,
			Note:            note,
			CreatedUsername: username,
		}).Error
	})
}

// Use mencatat bahan habis pakai yang diambil pelukis dari gudang.
func (r *inventoryRepository) Use(productID int, quantity float64, note, username string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		product, stock, err := lockProduct(tx, productID)
		if err != nil {
			return err
		}
		if product.StockRole != productEntity.RoleConsumable || !product.IsActive {
			return fmt.Errorf("%s tidak dikurangi manual oleh pelukis", product.Name)
		}

		quantity = round(quantity)
		if quantity < epsilon {
			return errors.New("jumlah terlalu kecil")
		}
		if quantity > stock+epsilon {
			return fmt.Errorf("stok %s tinggal %g %s", product.Name, stock, product.StockUnit())
		}

		return tx.Create(&entity.StockMovement{
			ProductID:       productID,
			Type:            entity.TypeConsumption,
			Quantity:        -quantity,
			Note:            note,
			CreatedUsername: username,
		}).Error
	})
}

type ProductStock struct {
	productEntity.MasterProduct
	Stock float64
}

// FindProductsByRole berisi barang aktif dengan kegunaan tertentu dan stoknya.
func FindProductsByRole(tx *gorm.DB, role string) ([]ProductStock, error) {
	var products []ProductStock

	err := tx.Raw(`
		SELECT p.*, COALESCE((
			SELECT SUM(m.quantity) FROM stock_movements m WHERE m.product_id = p.id
		), 0) AS stock
		FROM master_products p
		WHERE p.stock_role = ? AND p.is_active AND p.is_stocked
		ORDER BY p.id`, role).Scan(&products).Error

	return products, err
}

func round(value float64) float64 {
	return math.Round(value*1e6) / 1e6
}

// lockProduct mengunci baris produk supaya dua transaksi tidak memakai stok
// yang sama bersamaan, lalu mengembalikan stoknya saat ini.
func lockProduct(tx *gorm.DB, productID int) (*productEntity.MasterProduct, float64, error) {
	var product productEntity.MasterProduct

	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&product, productID).Error; err != nil {
		return nil, 0, err
	}

	var stock float64

	err := tx.Model(&entity.StockMovement{}).
		Where("product_id = ?", productID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&stock).Error

	return &product, stock, err
}

type productQuantity struct {
	ProductID int
	Quantity  float64
}

// SyncCommissionUsage menyamakan mutasi stok sebuah pesanan dengan bahan yang
// tercatat di pesanan itu. Hanya selisihnya yang ditulis, jadi aman dipanggil
// berulang kali. consuming=false berarti semua bahan dikembalikan.
func SyncCommissionUsage(tx *gorm.DB, commissionID uint, consuming bool, username string) error {
	delta := map[int]float64{}

	if consuming {
		var needed []productQuantity

		if err := tx.Raw(`
			SELECT m.product_id, SUM(m.quantity * m.stock_ratio) AS quantity
			FROM commission_item_materials m
			JOIN commission_items i ON i.id = m.commission_item_id
			WHERE i.commission_id = ? AND m.product_id IS NOT NULL
			GROUP BY m.product_id
			UNION ALL
			SELECT u.product_id, SUM(u.quantity)
			FROM commission_item_usages u
			JOIN commission_items i ON i.id = u.commission_item_id
			WHERE i.commission_id = ?
			GROUP BY u.product_id`, commissionID, commissionID).Scan(&needed).Error; err != nil {
			return err
		}

		for _, n := range needed {
			delta[n.ProductID] += n.Quantity
		}
	}

	var used []productQuantity

	if err := tx.Raw(`
		SELECT product_id, -SUM(quantity) AS quantity
		FROM stock_movements
		WHERE commission_id = ?
		GROUP BY product_id`, commissionID).Scan(&used).Error; err != nil {
		return err
	}

	for _, u := range used {
		delta[u.ProductID] -= u.Quantity
	}

	// Urutan tetap supaya dua transaksi tidak saling menunggu kunci.
	productIDs := make([]int, 0, len(delta))
	for id := range delta {
		productIDs = append(productIDs, id)
	}
	sort.Ints(productIDs)

	for _, id := range productIDs {
		quantity := round(delta[id])
		if math.Abs(quantity) < epsilon {
			continue
		}

		product, stock, err := lockProduct(tx, id)
		if err != nil {
			return err
		}

		movementType := entity.TypeReturn
		if quantity > 0 {
			movementType = entity.TypeUsage

			if quantity > stock+epsilon {
				return fmt.Errorf(
					"stok %s tidak cukup: butuh %g, tersedia %g %s",
					product.Name, quantity, stock, product.StockUnit(),
				)
			}
		}

		if err := tx.Create(&entity.StockMovement{
			ProductID:       id,
			Type:            movementType,
			Quantity:        -quantity,
			CommissionID:    &commissionID,
			CreatedUsername: username,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}
