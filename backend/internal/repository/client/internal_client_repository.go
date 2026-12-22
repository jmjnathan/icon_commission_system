package repository

import (
	"time"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/client"
	"gorm.io/gorm"
)

type ClientRepository interface {
	FindAll() ([]entity.Client, error)
	FindByID(id uint) (*entity.Client, error)
	Create(client *entity.Client) error
	Update(client *entity.Client) error
	Delete(id uint) error
}

type clientRepository struct {
	db *gorm.DB
}

func NewClientRepository(db *gorm.DB) ClientRepository {
	return &clientRepository{db: db}
}

func (r *clientRepository) FindAll() ([]entity.Client, error) {
	var clients []entity.Client
	if err := r.db.Order("name ASC").Find(&clients).Error; err != nil {
		return nil, err
	}

	var orders []struct {
		ClientID   uint
		Total      int
		FirstOrder time.Time
	}
	if err := r.db.Raw(`
		SELECT client_id, COUNT(*) AS total, MIN(order_date) AS first_order
		FROM commissions
		WHERE status <> 'cancelled'
		GROUP BY client_id`).Scan(&orders).Error; err != nil {
		return nil, err
	}

	byClient := make(map[uint]int, len(orders))
	for i, order := range orders {
		byClient[order.ClientID] = i
	}
	for i := range clients {
		if index, ok := byClient[clients[i].ID]; ok {
			clients[i].TotalOrders = orders[index].Total
			clients[i].FirstOrderDate = &orders[index].FirstOrder
		}
	}

	return clients, nil
}

func (r *clientRepository) FindByID(id uint) (*entity.Client, error) {
	var client entity.Client
	err := r.db.First(&client, id).Error
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *clientRepository) Create(client *entity.Client) error {
	return r.db.Create(client).Error
}

func (r *clientRepository) Update(client *entity.Client) error {
	return r.db.Save(client).Error
}

func (r *clientRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Client{}, id).Error
}
