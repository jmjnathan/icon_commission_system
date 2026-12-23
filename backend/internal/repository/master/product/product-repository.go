package product

import (
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	"gorm.io/gorm"
)

type ProductRepository interface {
	FindAll() ([]entity.MasterProduct, error)
	FindByID(id uint) (*entity.MasterProduct, error)
	Search(keyword string) ([]entity.MasterProduct, error)

	Create(product *entity.MasterProduct) error
	Update(product *entity.MasterProduct) error
	Delete(id uint) error
	IsUsed(id uint) (bool, error)
	IsUsedInStock(id uint) (bool, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{
		db: db,
	}
}

func (r *productRepository) FindAll() ([]entity.MasterProduct, error) {
	var products []entity.MasterProduct

	err := r.db.
		Order("name ASC").
		Find(&products).Error

	return products, err
}

func (r *productRepository) FindByID(id uint) (*entity.MasterProduct, error) {
	var product entity.MasterProduct

	err := r.db.
		First(&product, id).Error

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) Search(
	keyword string,
) ([]entity.MasterProduct, error) {

	var products []entity.MasterProduct

	err := r.db.
		Where("name ILIKE ?", "%"+keyword+"%").
		Where("is_active = ?", true).
		Order("name ASC").
		Find(&products).Error

	return products, err
}

func (r *productRepository) Create(
	product *entity.MasterProduct,
) error {
	return r.db.Create(product).Error
}

func (r *productRepository) Update(
	product *entity.MasterProduct,
) error {

	return r.db.
		Model(&entity.MasterProduct{}).
		Where("id = ?", product.ID).
		Updates(map[string]interface{}{
			"name":         product.Name,
			"unit":         product.Unit,
			"description":  product.Description,
			"is_active":    product.IsActive,
			"is_stocked":   product.IsStocked,
			"min_stock":    product.MinStock,
			"stock_role":   product.StockRole,
			"fabric_width": product.FabricWidth,
			"pack_size":    product.PackSize,
			"material_id":  product.MaterialID,
			"board_length": product.BoardLength,
			"board_width":  product.BoardWidth,
		}).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.
		Delete(&entity.MasterProduct{}, id).
		Error
}

// IsUsedInStock menandakan produk sudah punya mutasi stok atau dipakai
// sebagai barang gudang sebuah komponen bahan.
func (r *productRepository) IsUsedInStock(id uint) (bool, error) {
	var used bool

	err := r.db.Raw(`
		SELECT EXISTS (SELECT 1 FROM stock_movements WHERE product_id = @id)
			OR EXISTS (SELECT 1 FROM material_component_variants WHERE product_id = @id)
			OR EXISTS (SELECT 1 FROM commission_item_usages WHERE product_id = @id)`,
		map[string]interface{}{"id": id}).Scan(&used).Error

	return used, err
}

func (r *productRepository) IsUsed(id uint) (bool, error) {
	var ordered bool

	if err := r.db.Raw(
		`SELECT EXISTS (SELECT 1 FROM purchase_order_items WHERE product_id = @id)
			OR EXISTS (SELECT 1 FROM purchase_requests WHERE product_id = @id)`,
		map[string]interface{}{"id": id},
	).Scan(&ordered).Error; err != nil || ordered {
		return ordered, err
	}

	return r.IsUsedInStock(id)
}
