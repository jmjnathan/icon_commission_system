package purchase_order

import (
	"errors"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/purchasing/purchase-order"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/purchasing/purchase-order"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const pendingRequest = "purchase_order_id IS NULL AND rejected_at IS NULL"

var errRequestProcessed = errors.New("permintaan ini sudah diproses")

type PurchaseRequestRepository interface {
	FindAll() ([]dto.PurchaseRequestResponse, error)
	FindProduct(id int) (*productEntity.MasterProduct, error)
	Create(request *entity.PurchaseRequest) error
	Link(id uint, product *productEntity.MasterProduct) error
	Reject(id uint, reason string) error
	DeleteOwn(id uint, username string) error
}

type purchaseRequestRepository struct {
	db *gorm.DB
}

func NewPurchaseRequestRepository(db *gorm.DB) PurchaseRequestRepository {
	return &purchaseRequestRepository{db: db}
}

func (r *purchaseRequestRepository) FindAll() ([]dto.PurchaseRequestResponse, error) {
	requests := []dto.PurchaseRequestResponse{}

	err := r.db.Raw(`
		SELECT r.id, r.product_id, r.quantity, r.note, r.reject_reason,
			r.created_username, r.created_at, r.purchase_order_id,
			COALESCE(p.name, r.item_name) AS item_name,
			COALESCE(p.unit, '') AS unit,
			COALESCE(p.pack_size, 1) AS pack_size,
			CASE WHEN p.stock_role = 'gold_leaf' THEN 'lembar' ELSE COALESCE(p.unit, '') END AS stock_unit,
			COALESCE((SELECT SUM(m.quantity) FROM stock_movements m WHERE m.product_id = r.product_id), 0) AS stock,
			CASE
				WHEN r.rejected_at IS NOT NULL THEN 'rejected'
				ELSE COALESCE(o.status, 'pending')
			END AS status,
			COALESCE(o.document_no, '') AS document_no,
			(
				SELECT i.unit_price
				FROM purchase_order_items i
				JOIN purchase_orders b ON b.id = i.purchase_order_id
				WHERE i.product_id = r.product_id AND b.status NOT IN ('draft', 'cancelled')
				ORDER BY b.order_date DESC, i.id DESC
				LIMIT 1
			) AS last_price
		FROM purchase_requests r
		LEFT JOIN master_products p ON p.id = r.product_id
		LEFT JOIN purchase_orders o ON o.id = r.purchase_order_id
		ORDER BY r.id DESC`).Scan(&requests).Error

	return requests, err
}

func (r *purchaseRequestRepository) FindProduct(id int) (*productEntity.MasterProduct, error) {
	var product productEntity.MasterProduct
	if err := r.db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *purchaseRequestRepository) Create(request *entity.PurchaseRequest) error {
	return r.db.Create(request).Error
}

// updatePending mengubah permintaan hanya kalau belum diproses.
func (r *purchaseRequestRepository) updatePending(id uint, values map[string]any) error {
	result := r.db.Model(&entity.PurchaseRequest{}).
		Where("id = ? AND "+pendingRequest, id).
		Updates(values)
	return r.checkAffected(result, id)
}

func (r *purchaseRequestRepository) checkAffected(result *gorm.DB, id uint) error {
	if result.Error != nil || result.RowsAffected > 0 {
		return result.Error
	}
	if err := r.db.First(&entity.PurchaseRequest{}, id).Error; err != nil {
		return err
	}
	return errRequestProcessed
}

func (r *purchaseRequestRepository) Link(id uint, product *productEntity.MasterProduct) error {
	return r.updatePending(id, map[string]any{"product_id": product.ID})
}

func (r *purchaseRequestRepository) Reject(id uint, reason string) error {
	return r.updatePending(id, map[string]any{"rejected_at": time.Now(), "reject_reason": reason})
}

func (r *purchaseRequestRepository) DeleteOwn(id uint, username string) error {
	if err := r.db.Where("created_username = ?", username).
		First(&entity.PurchaseRequest{}, id).Error; err != nil {
		return err
	}
	result := r.db.Where(pendingRequest).Delete(&entity.PurchaseRequest{}, id)
	return r.checkAffected(result, id)
}

// attachRequests memasukkan permintaan ke PO. Permintaan yang barangnya
// dikeluarkan admin dari PO tetap menunggu.
func attachRequests(tx *gorm.DB, purchaseOrderID int, items []entity.PurchaseOrderItem, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}

	var requests []entity.PurchaseRequest
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id IN ? AND "+pendingRequest, ids).
		Order("id").
		Find(&requests).Error; err != nil {
		return err
	}
	if len(requests) < len(ids) {
		return errors.New("ada permintaan yang sudah diproses, muat ulang daftarnya")
	}

	return tx.Model(&entity.PurchaseRequest{}).
		Where("id IN ? AND product_id IN ?", ids, productIDs(items)).
		Update("purchase_order_id", purchaseOrderID).Error
}

// releaseRequests mengembalikan permintaan ke daftar tunggu, kecuali yang
// barangnya masih ada di kept.
func releaseRequests(tx *gorm.DB, purchaseOrderID int, kept []entity.PurchaseOrderItem) error {
	query := tx.Model(&entity.PurchaseRequest{}).Where("purchase_order_id = ?", purchaseOrderID)
	if len(kept) > 0 {
		query = query.Where("product_id NOT IN ?", productIDs(kept))
	}
	return query.Update("purchase_order_id", nil).Error
}

func productIDs(items []entity.PurchaseOrderItem) []int {
	ids := make([]int, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ProductID)
	}
	return ids
}
