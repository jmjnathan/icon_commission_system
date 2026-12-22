package purchase_order

import (
	"fmt"

	cashoutEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/cashout"
	inventoryEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/inventory"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/purchasing/purchase-order"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PurchaseOrderRepository interface {
	FindAll() ([]entity.PurchaseOrder, error)
	FindByID(id uint) (*entity.PurchaseOrder, error)
	FindItems(purchaseOrderID uint) ([]entity.PurchaseOrderItem, error)
	FindProducts(items []entity.PurchaseOrderItem) (map[int]productEntity.MasterProduct, error)
	FindReceivedQuantities(purchaseOrderID uint) (map[int]float64, error)
	FindPaidIDs() (map[int]bool, error)
	FindReceipts() ([]entity.GoodsReceipt, error)

	Create(po *entity.PurchaseOrder, items []entity.PurchaseOrderItem, requestIDs []uint) error
	Mutate(id uint, fn func(tx PurchaseOrderTx, po *entity.PurchaseOrder) error) error
}

// PurchaseOrderTx adalah operasi yang dipakai di dalam Mutate, saat baris
// purchase order sudah terkunci.
type PurchaseOrderTx interface {
	FindItems(purchaseOrderID uint) ([]entity.PurchaseOrderItem, error)
	FindProducts(items []entity.PurchaseOrderItem) (map[int]productEntity.MasterProduct, error)
	FindReceivedQuantities(purchaseOrderID uint) (map[int]float64, error)
	IsPaid(purchaseOrderID int) (bool, error)

	Save(po *entity.PurchaseOrder) error
	ReplaceItems(purchaseOrderID int, items []entity.PurchaseOrderItem) error
	CreateReceipt(receipt *entity.GoodsReceipt) error
	CreateCashOut(cashOut *cashoutEntity.CashOut) error
	Delete(purchaseOrderID int) error
	ReleaseRequests(purchaseOrderID int) error
}

type purchaseOrderRepository struct {
	db *gorm.DB
}

func NewPurchaseOrderRepository(db *gorm.DB) PurchaseOrderRepository {
	return &purchaseOrderRepository{
		db: db,
	}
}

func (r *purchaseOrderRepository) FindAll() ([]entity.PurchaseOrder, error) {
	var purchaseOrders []entity.PurchaseOrder

	err := r.db.
		Order("order_date DESC, id DESC").
		Find(&purchaseOrders).Error

	return purchaseOrders, err
}

func (r *purchaseOrderRepository) FindByID(id uint) (*entity.PurchaseOrder, error) {
	var purchaseOrder entity.PurchaseOrder

	if err := r.db.First(&purchaseOrder, id).Error; err != nil {
		return nil, err
	}

	return &purchaseOrder, nil
}

func (r *purchaseOrderRepository) FindItems(purchaseOrderID uint) ([]entity.PurchaseOrderItem, error) {
	var items []entity.PurchaseOrderItem

	err := r.db.
		Where("purchase_order_id = ?", purchaseOrderID).
		Order("id ASC").
		Find(&items).Error

	return items, err
}

func (r *purchaseOrderRepository) FindProducts(
	items []entity.PurchaseOrderItem,
) (map[int]productEntity.MasterProduct, error) {
	ids := make([]int, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ProductID)
	}

	var products []productEntity.MasterProduct
	if err := r.db.Where("id IN ?", ids).Find(&products).Error; err != nil {
		return nil, err
	}

	result := make(map[int]productEntity.MasterProduct, len(products))
	for _, product := range products {
		result[product.ID] = product
	}

	return result, nil
}

// FindReceivedQuantities mengembalikan jumlah yang sudah diterima per item PO.
func (r *purchaseOrderRepository) FindReceivedQuantities(purchaseOrderID uint) (map[int]float64, error) {
	var rows []struct {
		PurchaseOrderItemID int
		Quantity            float64
	}

	err := r.db.Raw(`
		SELECT i.purchase_order_item_id, SUM(i.quantity) AS quantity
		FROM goods_receipt_items i
		JOIN goods_receipts g ON g.id = i.goods_receipt_id
		WHERE g.purchase_order_id = ?
		GROUP BY i.purchase_order_item_id`, purchaseOrderID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make(map[int]float64, len(rows))
	for _, row := range rows {
		result[row.PurchaseOrderItemID] = row.Quantity
	}

	return result, nil
}

func (r *purchaseOrderRepository) FindPaidIDs() (map[int]bool, error) {
	var ids []int

	if err := r.db.Model(&cashoutEntity.CashOut{}).
		Where("purchase_order_id IS NOT NULL").
		Pluck("purchase_order_id", &ids).Error; err != nil {
		return nil, err
	}

	result := make(map[int]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}

	return result, nil
}

func (r *purchaseOrderRepository) FindReceipts() ([]entity.GoodsReceipt, error) {
	receipts := []entity.GoodsReceipt{}

	err := r.db.
		Preload("Items").
		Preload("PurchaseOrder").
		Order("id DESC").
		Find(&receipts).Error

	return receipts, err
}

func (r *purchaseOrderRepository) Create(
	po *entity.PurchaseOrder,
	items []entity.PurchaseOrderItem,
	requestIDs []uint,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(po).Error; err != nil {
			return err
		}

		if err := createItems(tx, po.ID, items); err != nil {
			return err
		}

		return attachRequests(tx, po.ID, items, requestIDs)
	})
}

func createItems(tx *gorm.DB, purchaseOrderID int, items []entity.PurchaseOrderItem) error {
	for i := range items {
		items[i].PurchaseOrderID = purchaseOrderID
	}

	return tx.Create(&items).Error
}

func (r *purchaseOrderRepository) Mutate(
	id uint,
	fn func(tx PurchaseOrderTx, po *entity.PurchaseOrder) error,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var po entity.PurchaseOrder

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&po, id).Error; err != nil {
			return err
		}

		return fn(&purchaseOrderTx{purchaseOrderRepository{db: tx}}, &po)
	})
}

type purchaseOrderTx struct {
	purchaseOrderRepository
}

func (t *purchaseOrderTx) IsPaid(purchaseOrderID int) (bool, error) {
	var count int64

	err := t.db.Model(&cashoutEntity.CashOut{}).
		Where("purchase_order_id = ?", purchaseOrderID).
		Count(&count).Error

	return count > 0, err
}

func (t *purchaseOrderTx) Save(po *entity.PurchaseOrder) error {
	return t.db.Save(po).Error
}

func (t *purchaseOrderTx) ReplaceItems(purchaseOrderID int, items []entity.PurchaseOrderItem) error {
	if err := t.db.
		Where("purchase_order_id = ?", purchaseOrderID).
		Delete(&entity.PurchaseOrderItem{}).Error; err != nil {
		return err
	}

	if err := createItems(t.db, purchaseOrderID, items); err != nil {
		return err
	}

	return releaseRequests(t.db, purchaseOrderID, items)
}

// ReleaseRequests mengembalikan semua permintaan di PO ini ke daftar tunggu.
func (t *purchaseOrderTx) ReleaseRequests(purchaseOrderID int) error {
	return releaseRequests(t.db, purchaseOrderID, nil)
}

// CreateReceipt menyimpan penerimaan sekaligus menambah stoknya.
func (t *purchaseOrderTx) CreateReceipt(receipt *entity.GoodsReceipt) error {
	if err := t.db.Omit("PurchaseOrder").Create(receipt).Error; err != nil {
		return err
	}

	receipt.DocumentNo = fmt.Sprintf("GR-%05d", receipt.ID)
	if err := t.db.Model(&entity.GoodsReceipt{}).
		Where("id = ?", receipt.ID).
		Update("document_no", receipt.DocumentNo).Error; err != nil {
		return err
	}

	movements := make([]inventoryEntity.StockMovement, 0, len(receipt.Items))
	for _, item := range receipt.Items {
		movements = append(movements, inventoryEntity.StockMovement{
			ProductID:       item.ProductID,
			Type:            inventoryEntity.TypeReceive,
			Quantity:        item.Quantity * item.PackSize,
			GoodsReceiptID:  &receipt.ID,
			Note:            receipt.DocumentNo,
			CreatedUsername: receipt.CreatedUsername,
		})
	}

	return t.db.Create(&movements).Error
}

func (t *purchaseOrderTx) CreateCashOut(cashOut *cashoutEntity.CashOut) error {
	return t.db.Create(cashOut).Error
}

func (t *purchaseOrderTx) Delete(purchaseOrderID int) error {
	if err := t.ReleaseRequests(purchaseOrderID); err != nil {
		return err
	}

	if err := t.db.
		Where("purchase_order_id = ?", purchaseOrderID).
		Delete(&entity.PurchaseOrderItem{}).Error; err != nil {
		return err
	}

	return t.db.Delete(&entity.PurchaseOrder{}, purchaseOrderID).Error
}
