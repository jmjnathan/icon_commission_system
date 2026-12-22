package commission

import (
	"errors"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	commissionRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
	masterRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master"
)

type CommissionItemMaterialUsecase interface {
	GetAll(commissionItemID uint) ([]entity.CommissionItemMaterial, error)

	Create(
		commissionItemID uint,
		req dto.CommissionItemMaterialRequest,
		username string,
	) (*entity.CommissionItemMaterial, error)

	Update(
		id uint,
		req dto.CommissionItemMaterialRequest,
		username string,
	) (*entity.CommissionItemMaterial, error)

	Delete(id uint, username string) error
}
type commissionItemMaterialUsecase struct {
	repo           commissionRepo.CommissionItemMaterialRepository
	commissionRepo commissionRepo.CommissionRepository
	variantRepo    masterRepo.MaterialComponentVariantRepository
}

func NewCommissionItemMaterialUsecase(
	repo commissionRepo.CommissionItemMaterialRepository,
	commissions commissionRepo.CommissionRepository,
	variantRepo masterRepo.MaterialComponentVariantRepository,
) CommissionItemMaterialUsecase {
	return &commissionItemMaterialUsecase{
		repo:           repo,
		commissionRepo: commissions,
		variantRepo:    variantRepo,
	}
}

func (u *commissionItemMaterialUsecase) GetAll(
	commissionItemID uint,
) ([]entity.CommissionItemMaterial, error) {

	return u.repo.FindAllByCommissionItemID(
		commissionItemID,
	)
}

// mutate menjalankan perubahan bahan lalu menyamakan stok pesanannya.
func (u *commissionItemMaterialUsecase) mutate(
	commissionItemID uint,
	username string,
	fn func(tx commissionRepo.CommissionTx) error,
) error {
	item, err := u.commissionRepo.FindItem(commissionItemID)
	if err != nil {
		return err
	}

	return u.commissionRepo.Mutate(item.CommissionID, func(
		tx commissionRepo.CommissionTx,
		commission *entity.Commission,
	) error {
		if commission.Status == statusCancelled {
			return errors.New("pesanan yang sudah dibatalkan tidak bisa diedit")
		}

		if err := fn(tx); err != nil {
			return err
		}

		return tx.SyncStock(commission.ID, usesMaterials(commission.Status), username)
	})
}

func (u *commissionItemMaterialUsecase) Create(
	commissionItemID uint,
	req dto.CommissionItemMaterialRequest,
	username string,
) (*entity.CommissionItemMaterial, error) {
	material, err := newMaterial(u.variantRepo, req, username)
	if err != nil {
		return nil, err
	}
	material.CommissionItemID = commissionItemID

	if err := u.mutate(commissionItemID, username, func(tx commissionRepo.CommissionTx) error {
		return tx.SaveMaterial(&material)
	}); err != nil {
		return nil, err
	}

	return u.repo.FindByID(material.ID)
}

func (u *commissionItemMaterialUsecase) Update(
	id uint,
	req dto.CommissionItemMaterialRequest,
	username string,
) (*entity.CommissionItemMaterial, error) {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if existing.MaterialComponentVariantID != req.MaterialComponentVariantID {
		replacement, err := newMaterial(u.variantRepo, req, username)
		if err != nil {
			return nil, err
		}

		existing.MaterialComponentVariantID = replacement.MaterialComponentVariantID
		existing.UnitPrice = replacement.UnitPrice
		existing.ProductID = replacement.ProductID
		existing.StockRatio = replacement.StockRatio
	}

	existing.Quantity = req.Quantity
	existing.TotalCost = req.Quantity * existing.UnitPrice
	existing.Remark = req.Remark
	existing.UpdatedUsername = username

	if err := u.mutate(existing.CommissionItemID, username, func(tx commissionRepo.CommissionTx) error {
		return tx.SaveMaterial(existing)
	}); err != nil {
		return nil, err
	}

	return u.repo.FindByID(id)
}

func (u *commissionItemMaterialUsecase) Delete(id uint, username string) error {
	existing, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	return u.mutate(existing.CommissionItemID, username, func(tx commissionRepo.CommissionTx) error {
		return tx.DeleteMaterial(id)
	})
}
