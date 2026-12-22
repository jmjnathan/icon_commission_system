package commission

import (
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	inventoryRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/inventory"
	"gorm.io/gorm/clause"
)

func (t *commissionTx) FindItems(commissionID uint) ([]entity.CommissionItem, error) {
	var items []entity.CommissionItem
	err := t.db.
		Preload("Size").
		Preload("Steps").
		Preload("Usages", orderByID).
		Where("commission_id = ?", commissionID).
		Order("id ASC").
		Find(&items).Error
	return items, err
}

func (t *commissionTx) SaveStep(itemID uint, step, status, username string) error {
	return t.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "commission_item_id"}, {Name: "step"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "updated_username", "updated_at"}),
	}).Create(&entity.CommissionItemStep{
		CommissionItemID: itemID,
		Step:             step,
		Status:           status,
		UpdatedUsername:  username,
	}).Error
}

func (t *commissionTx) ReopenShipping(commissionID uint, step string) error {
	items := t.db.Model(&entity.CommissionItem{}).
		Select("id").
		Where("commission_id = ?", commissionID)
	return t.db.Where("step = ? AND commission_item_id IN (?)", step, items).
		Delete(&entity.CommissionItemStep{}).Error
}

func (t *commissionTx) FindProduct(id int) (*productEntity.MasterProduct, error) {
	var product productEntity.MasterProduct
	if err := t.db.First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (t *commissionTx) FindProductsByRole(role string) ([]inventoryRepo.ProductStock, error) {
	return inventoryRepo.FindProductsByRole(t.db, role)
}

func (t *commissionTx) CreateUsage(usage *entity.CommissionItemUsage) error {
	return t.db.Create(usage).Error
}

func (t *commissionTx) SaveUsage(usage *entity.CommissionItemUsage) error {
	return t.db.Save(usage).Error
}

func (t *commissionTx) DeleteUsage(id uint) error {
	return t.db.Delete(&entity.CommissionItemUsage{}, id).Error
}

func (t *commissionTx) DeleteUsages(itemID uint, step string) error {
	return t.db.Where("commission_item_id = ? AND step = ?", itemID, step).
		Delete(&entity.CommissionItemUsage{}).Error
}

func (t *commissionTx) FindRevisions(commissionID uint) ([]entity.CommissionRevision, error) {
	var revisions []entity.CommissionRevision
	err := t.db.Where("commission_id = ?", commissionID).Order("id ASC").Find(&revisions).Error
	return revisions, err
}

func (t *commissionTx) FindRevision(commissionID, revisionID uint) (*entity.CommissionRevision, error) {
	var revision entity.CommissionRevision
	if err := t.db.Where("commission_id = ?", commissionID).
		First(&revision, revisionID).Error; err != nil {
		return nil, err
	}
	return &revision, nil
}

func (t *commissionTx) SaveRevision(revision *entity.CommissionRevision) error {
	return t.db.Save(revision).Error
}

func (t *commissionTx) DeleteRevision(id uint) error {
	return t.db.Delete(&entity.CommissionRevision{}, id).Error
}
