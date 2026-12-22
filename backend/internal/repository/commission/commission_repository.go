package commission

import (
	adminEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	"slices"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	inventoryRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/inventory"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CommissionRepository interface {
	FindAll() ([]entity.Commission, error)
	FindByID(id uint) (*entity.Commission, error)
	FindByShareToken(token string) (*entity.Commission, error)
	FindByStatus(statuses ...string) ([]entity.Commission, error)
	FindItem(id uint) (*entity.CommissionItem, error)
	IsPainter(username string) (bool, error)
	FindProgress(commissionID uint) ([]entity.CommissionProgress, error)
	Create(commission *entity.Commission) error
	Mutate(id uint, fn func(tx CommissionTx, commission *entity.Commission) error) error
}

// CommissionTx adalah operasi tulis yang hanya boleh dipakai di dalam Mutate.
type CommissionTx interface {
	SaveHeader(commission *entity.Commission) error
	ReplaceItems(commissionID uint, items []entity.CommissionItem) error
	CreatePayment(payment *entity.CommissionPayment) error
	DeletePayment(id uint) error
	Delete(commissionID uint) error

	ReplacePhotos(commissionID uint, photos []entity.CommissionPhoto) error
	FindMaterials(commissionID uint) ([]entity.CommissionItemMaterial, error)
	SaveMaterial(material *entity.CommissionItemMaterial) error
	DeleteMaterial(id uint) error
	LinkMaterialsToStock(commissionID uint) error
	SyncStock(commissionID uint, consuming bool, username string) error

	CreateProgress(progress *entity.CommissionProgress) error
	DeleteProgress(commissionID, progressID uint) error
	DeleteOwnProgress(commissionID, progressID uint, username string) error

	FindItems(commissionID uint) ([]entity.CommissionItem, error)
	SetPainter(itemID uint, username string) error
	SaveStep(itemID uint, step, status, username string) error
	ReopenShipping(commissionID uint, step string) error

	FindProduct(id int) (*productEntity.MasterProduct, error)
	FindProductsByRole(role string) ([]inventoryRepo.ProductStock, error)
	CreateUsage(usage *entity.CommissionItemUsage) error
	SaveUsage(usage *entity.CommissionItemUsage) error
	DeleteUsage(id uint) error
	DeleteUsages(itemID uint, step string) error

	FindRevisions(commissionID uint) ([]entity.CommissionRevision, error)
	FindRevision(commissionID, revisionID uint) (*entity.CommissionRevision, error)
	SaveRevision(revision *entity.CommissionRevision) error
	DeleteRevision(id uint) error
}

type commissionTx struct {
	db *gorm.DB
}

type commissionRepository struct {
	db *gorm.DB
}

func NewCommissionRepository(db *gorm.DB) CommissionRepository {
	return &commissionRepository{db: db}
}

func (r *commissionRepository) preloadAll(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Client").
		Preload("Items").
		Preload("Items.Saint").
		Preload("Items.Size").
		Preload("Items.Material").
		Preload("Items.Style").
		Preload("Items.Materials").
		Preload("Items.Materials.MaterialComponentVariant").
		Preload("Items.Materials.MaterialComponentVariant.MaterialComponent").
		Preload("Items.Steps").
		Preload("Items.Usages", orderByID).
		Preload("Photos").
		Preload("Payments").
		Preload("Revisions", orderByID)
}

func orderByID(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }

func (r *commissionRepository) FindAll() ([]entity.Commission, error) {
	var commissions []entity.Commission
	err := r.preloadAll(r.db).Order("id ASC").Find(&commissions).Error
	return commissions, err
}

func (r *commissionRepository) FindByID(id uint) (*entity.Commission, error) {
	var commission entity.Commission
	err := r.preloadAll(r.db).First(&commission, id).Error
	if err != nil {
		return nil, err
	}
	return &commission, nil
}

func (r *commissionRepository) FindItem(id uint) (*entity.CommissionItem, error) {
	var item entity.CommissionItem
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *commissionRepository) IsPainter(username string) (bool, error) {
	var count int64
	err := r.db.Model(&adminEntity.Admin{}).
		Where("username = ? AND role = ?", username, adminEntity.RolePainter).
		Count(&count).Error
	return count > 0, err
}

func (t *commissionTx) SetPainter(itemID uint, username string) error {
	return t.db.Model(&entity.CommissionItem{}).
		Where("id = ?", itemID).
		Update("painter_username", username).Error
}

func (r *commissionRepository) Create(commission *entity.Commission) error {
	return r.db.Create(commission).Error
}

// Mutate mengunci baris commission lalu menjalankan fn dalam satu transaksi,
// supaya hitungan pembayaran aman dari request yang datang bersamaan.
func (r *commissionRepository) Mutate(
	id uint,
	fn func(tx CommissionTx, commission *entity.Commission) error,
) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var commission entity.Commission

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&commission, id).Error; err != nil {
			return err
		}

		if err := tx.Where("commission_id = ?", id).
			Find(&commission.Payments).Error; err != nil {
			return err
		}

		return fn(&commissionTx{db: tx}, &commission)
	})
}

// SaveHeader menyimpan kolom commission saja, tanpa relasinya.
func (t *commissionTx) SaveHeader(commission *entity.Commission) error {
	return t.db.Omit(clause.Associations).Save(commission).Error
}

// deleteItems menghapus semua item pesanan selain yang ada di keep, beserta
// papan kerjanya.
func (t *commissionTx) deleteItems(commissionID uint, keep []uint) error {
	items := t.db.Model(&entity.CommissionItem{}).
		Select("id").
		Where("commission_id = ?", commissionID)
	if len(keep) > 0 {
		items = items.Where("id NOT IN ?", keep)
	}

	var itemIDs []uint
	if err := items.Find(&itemIDs).Error; err != nil || len(itemIDs) == 0 {
		return err
	}

	for _, model := range []any{
		&entity.CommissionItemMaterial{},
		&entity.CommissionItemStep{},
		&entity.CommissionItemUsage{},
	} {
		if err := t.db.Where("commission_item_id IN ?", itemIDs).Delete(model).Error; err != nil {
			return err
		}
	}

	if err := t.db.Model(&entity.CommissionProgress{}).
		Where("commission_item_id IN ?", itemIDs).
		Update("commission_item_id", nil).Error; err != nil {
		return err
	}

	return t.db.Delete(&entity.CommissionItem{}, itemIDs).Error
}

func (t *commissionTx) ReplaceItems(commissionID uint, items []entity.CommissionItem) error {
	var existing []uint
	if err := t.db.Model(&entity.CommissionItem{}).
		Where("commission_id = ?", commissionID).
		Pluck("id", &existing).Error; err != nil {
		return err
	}

	// ID yang tidak dikenal atau dikirim dua kali dianggap item baru.
	var keep []uint
	for i := range items {
		items[i].CommissionID = commissionID
		if !slices.Contains(existing, items[i].ID) || slices.Contains(keep, items[i].ID) {
			items[i].ID = 0
			continue
		}
		keep = append(keep, items[i].ID)
	}

	if err := t.deleteItems(commissionID, keep); err != nil {
		return err
	}
	if len(keep) > 0 {
		if err := t.db.Where("commission_item_id IN ?", keep).
			Delete(&entity.CommissionItemMaterial{}).Error; err != nil {
			return err
		}
	}

	for i := range items {
		materials := items[i].Materials
		if err := t.db.Omit(clause.Associations).Save(&items[i]).Error; err != nil {
			return err
		}
		if len(materials) == 0 {
			continue
		}
		for m := range materials {
			materials[m].CommissionItemID = items[i].ID
		}
		if err := t.db.Omit(clause.Associations).Create(&materials).Error; err != nil {
			return err
		}
	}
	return nil
}

func (t *commissionTx) CreatePayment(payment *entity.CommissionPayment) error {
	return t.db.Create(payment).Error
}

func (t *commissionTx) Delete(commissionID uint) error {
	if err := t.deleteItems(commissionID, nil); err != nil {
		return err
	}

	if err := t.db.Where("commission_id = ?", commissionID).
		Delete(&entity.CommissionRevision{}).Error; err != nil {
		return err
	}

	if err := t.ReplacePhotos(commissionID, nil); err != nil {
		return err
	}

	if err := t.db.Where("commission_id = ?", commissionID).
		Delete(&entity.CommissionProgress{}).Error; err != nil {
		return err
	}

	return t.db.Delete(&entity.Commission{}, commissionID).Error
}

func (t *commissionTx) ReplacePhotos(commissionID uint, photos []entity.CommissionPhoto) error {
	if err := t.db.Where("commission_id = ?", commissionID).
		Delete(&entity.CommissionPhoto{}).Error; err != nil {
		return err
	}

	if len(photos) == 0 {
		return nil
	}

	for i := range photos {
		photos[i].CommissionID = commissionID
	}

	return t.db.Create(&photos).Error
}

func (t *commissionTx) FindMaterials(commissionID uint) ([]entity.CommissionItemMaterial, error) {
	var materials []entity.CommissionItemMaterial

	err := t.db.
		Joins("JOIN commission_items i ON i.id = commission_item_materials.commission_item_id").
		Where("i.commission_id = ?", commissionID).
		Find(&materials).Error

	return materials, err
}

func (t *commissionTx) SaveMaterial(material *entity.CommissionItemMaterial) error {
	return t.db.Omit(clause.Associations).Save(material).Error
}

func (t *commissionTx) DeleteMaterial(id uint) error {
	return t.db.Delete(&entity.CommissionItemMaterial{}, id).Error
}

// LinkMaterialsToStock melengkapi bahan yang dicatat sebelum komponennya
// dihubungkan ke barang gudang.
func (t *commissionTx) LinkMaterialsToStock(commissionID uint) error {
	return t.db.Exec(`
		UPDATE commission_item_materials m
		SET product_id = v.product_id, stock_ratio = v.stock_ratio
		FROM material_component_variants v, commission_items i
		WHERE v.id = m.material_component_variant_id
			AND i.id = m.commission_item_id
			AND i.commission_id = ?
			AND m.product_id IS NULL
			AND v.product_id IS NOT NULL`, commissionID).Error
}

func (t *commissionTx) SyncStock(commissionID uint, consuming bool, username string) error {
	return inventoryRepo.SyncCommissionUsage(t.db, commissionID, consuming, username)
}

func (r *commissionRepository) FindProgress(commissionID uint) ([]entity.CommissionProgress, error) {
	progress := []entity.CommissionProgress{}
	err := r.db.Where("commission_id = ?", commissionID).Order("id ASC").Find(&progress).Error
	return progress, err
}

func (t *commissionTx) CreateProgress(progress *entity.CommissionProgress) error {
	return t.db.Create(progress).Error
}

func (t *commissionTx) DeleteProgress(commissionID, progressID uint) error {
	result := t.db.Where("commission_id = ?", commissionID).
		Delete(&entity.CommissionProgress{}, progressID)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *commissionRepository) FindByShareToken(token string) (*entity.Commission, error) {
	var commission entity.Commission

	err := r.db.
		Preload("Client").
		Preload("Items").
		Preload("Items.Saint").
		Preload("Items.Size").
		Preload("Items.Style").
		Preload("Items.Steps").
		Preload("Revisions", orderByID).
		Where("share_token = ?", token).
		First(&commission).Error
	if err != nil {
		return nil, err
	}

	return &commission, nil
}

func (t *commissionTx) DeletePayment(id uint) error {
	return t.db.Delete(&entity.CommissionPayment{}, id).Error
}

func (r *commissionRepository) FindByStatus(statuses ...string) ([]entity.Commission, error) {
	var commissions []entity.Commission
	err := r.preloadAll(r.db).
		Where("status IN ?", statuses).
		Order("deadline ASC, id ASC").
		Find(&commissions).Error
	return commissions, err
}

func (t *commissionTx) DeleteOwnProgress(commissionID, progressID uint, username string) error {
	result := t.db.Where("commission_id = ? AND created_username = ?", commissionID, username).
		Delete(&entity.CommissionProgress{}, progressID)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
