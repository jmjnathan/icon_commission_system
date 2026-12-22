package orderrequest

import (
	"errors"
	"time"

	client "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/client"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrProcessed = errors.New("permintaan ini sudah diproses, muat ulang halamannya")

type Masters struct {
	Saints    []master.MasterSaints
	Sizes     []master.MasterSize
	Materials []master.MasterMaterial
	Styles    []master.MasterStyle
}

type OrderRequestRepository interface {
	Masters() (*Masters, error)
	Create(request *entity.OrderRequest) error
	FindAll() ([]entity.OrderRequest, error)
	FindByID(id uint) (*entity.OrderRequest, error)
	CountNew() (int64, error)
	Clients() ([]client.Client, error)
	Accept(id uint, username string, createOrder func(tx *gorm.DB, request *entity.OrderRequest) (uint, error)) error
	Reject(id uint, reason, username string) error
	MarkContacted(id uint) error
	Delete(id uint) (*entity.OrderRequest, error)
}

type orderRequestRepository struct {
	db *gorm.DB
}

func NewOrderRequestRepository(db *gorm.DB) OrderRequestRepository {
	return &orderRequestRepository{db: db}
}

// Masters hanya berisi pilihan yang masih aktif.
func (r *orderRequestRepository) Masters() (*Masters, error) {
	var m Masters
	for _, list := range []any{&m.Saints, &m.Sizes, &m.Materials, &m.Styles} {
		if err := r.db.Where("LOWER(status) = 'active'").Order("name").Find(list).Error; err != nil {
			return nil, err
		}
	}
	return &m, nil
}

func (r *orderRequestRepository) Create(request *entity.OrderRequest) error {
	return r.db.Create(request).Error
}

func (r *orderRequestRepository) FindAll() ([]entity.OrderRequest, error) {
	var requests []entity.OrderRequest
	err := r.db.Preload("Commission").Order("id DESC").Find(&requests).Error
	return requests, err
}

func (r *orderRequestRepository) FindByID(id uint) (*entity.OrderRequest, error) {
	var request entity.OrderRequest
	if err := r.db.Preload("Commission").First(&request, id).Error; err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *orderRequestRepository) CountNew() (int64, error) {
	var total int64
	err := r.db.Model(&entity.OrderRequest{}).Where("status = ?", entity.StatusNew).Count(&total).Error
	return total, err
}

func (r *orderRequestRepository) Clients() ([]client.Client, error) {
	var clients []client.Client
	err := r.db.Order("id").Find(&clients).Error
	return clients, err
}

// mutate mengunci permintaannya, supaya dua admin tidak memprosesnya bersamaan.
func (r *orderRequestRepository) mutate(id uint, fn func(tx *gorm.DB, request *entity.OrderRequest) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var request entity.OrderRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&request, id).Error; err != nil {
			return err
		}
		if request.CommissionID != nil {
			var orders int64
			if err := tx.Table("commissions").Where("id = ?", *request.CommissionID).Count(&orders).Error; err != nil {
				return err
			}
			// Pesanan yang sudah dihapus boleh dibuat lagi dari permintaannya.
			if orders > 0 {
				return ErrProcessed
			}
		}
		return fn(tx, &request)
	})
}

func (r *orderRequestRepository) Accept(
	id uint,
	username string,
	createOrder func(tx *gorm.DB, request *entity.OrderRequest) (uint, error),
) error {
	return r.mutate(id, func(tx *gorm.DB, request *entity.OrderRequest) error {
		commissionID, err := createOrder(tx, request)
		if err != nil {
			return err
		}
		return tx.Model(request).Updates(map[string]any{
			"status": entity.StatusAccepted, "commission_id": commissionID,
			"reject_reason": "", "contacted_at": nil,
			"processed_username": username, "processed_at": time.Now(),
		}).Error
	})
}

func (r *orderRequestRepository) Reject(id uint, reason, username string) error {
	return r.mutate(id, func(tx *gorm.DB, request *entity.OrderRequest) error {
		return tx.Model(request).Updates(map[string]any{
			"status": entity.StatusRejected, "commission_id": nil, "reject_reason": reason,
			"processed_username": username, "processed_at": time.Now(),
		}).Error
	})
}

func (r *orderRequestRepository) MarkContacted(id uint) error {
	result := r.db.Model(&entity.OrderRequest{}).Where("id = ?", id).Update("contacted_at", time.Now())
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *orderRequestRepository) Delete(id uint) (*entity.OrderRequest, error) {
	var deleted entity.OrderRequest
	err := r.mutate(id, func(tx *gorm.DB, request *entity.OrderRequest) error {
		deleted = *request
		return tx.Delete(request).Error
	})
	return &deleted, err
}
