package inventory

import (
	"errors"
	"strings"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/inventory"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/inventory"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/inventory"
)

type InventoryUsecase interface {
	GetStock() ([]dto.StockResponse, error)
	GetMovements(productID int) ([]entity.StockMovement, error)
	Adjust(req dto.AdjustmentRequest, username string) error
}

type inventoryUsecase struct {
	repo repository.InventoryRepository
}

func NewInventoryUsecase(repo repository.InventoryRepository) InventoryUsecase {
	return &inventoryUsecase{repo: repo}
}

func (u *inventoryUsecase) GetStock() ([]dto.StockResponse, error) {
	return u.repo.FindStock()
}

func (u *inventoryUsecase) GetMovements(productID int) ([]entity.StockMovement, error) {
	return u.repo.FindMovements(productID)
}

func (u *inventoryUsecase) Adjust(req dto.AdjustmentRequest, username string) error {
	note := strings.TrimSpace(req.Note)
	if note == "" {
		return errors.New("alasan penyesuaian wajib diisi")
	}

	return u.repo.Adjust(req.ProductID, *req.ActualQuantity, note, username)
}
