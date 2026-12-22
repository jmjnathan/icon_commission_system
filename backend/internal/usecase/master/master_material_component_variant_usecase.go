package master

import (
	"errors"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/master"
	admin "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master"
	productRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master/product"
)

type MaterialComponentVariantUsecase interface {
	GetAll() ([]entity.MaterialComponentVariant, error)

	GetByMaterialComponentID(
		materialComponentID uint,
	) ([]entity.MaterialComponentVariant, error)

	Create(
		materialComponentID uint,
		req dto.MaterialComponentVariantRequest,
		username string,
	) (*entity.MaterialComponentVariant, error)

	Update(
		id uint,
		req dto.MaterialComponentVariantRequest,
		username string,
	) (*entity.MaterialComponentVariant, error)

	Delete(id uint) error
}

type materialComponentVariantUsecase struct {
	repo        repository.MaterialComponentVariantRepository
	productRepo productRepo.ProductRepository
}

func NewMaterialComponentVariantUsecase(
	repo repository.MaterialComponentVariantRepository,
	productRepo productRepo.ProductRepository,
) MaterialComponentVariantUsecase {
	return &materialComponentVariantUsecase{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (u *materialComponentVariantUsecase) GetAll() (
	[]entity.MaterialComponentVariant,
	error,
) {
	return u.repo.FindAll()
}

func (u *materialComponentVariantUsecase) GetByMaterialComponentID(
	materialComponentID uint,
) ([]entity.MaterialComponentVariant, error) {
	return u.repo.FindByMaterialComponentID(
		materialComponentID,
	)
}

func (u *materialComponentVariantUsecase) validateProduct(productID *int) error {
	if productID == nil {
		return nil
	}

	product, err := u.productRepo.FindByID(uint(*productID))
	if err != nil {
		return errors.New("produk gudang tidak ditemukan")
	}

	if !product.IsStocked {
		return errors.New("produk yang dipilih bukan barang stok")
	}

	return nil
}

func stockRatio(ratio float64) float64 {
	if ratio <= 0 {
		return 1
	}
	return ratio
}

func (u *materialComponentVariantUsecase) Create(
	materialComponentID uint,
	req dto.MaterialComponentVariantRequest,
	username string,
) (*entity.MaterialComponentVariant, error) {

	if err := u.validateProduct(req.ProductID); err != nil {
		return nil, err
	}

	variant := &entity.MaterialComponentVariant{
		MaterialComponentID: materialComponentID,
		Specification:       req.Specification,
		Length:              req.Length,
		Width:               req.Width,
		Thickness:           req.Thickness,
		Unit:                req.Unit,
		UnitPrice:           req.UnitPrice,
		Remark:              req.Remark,
		ProductID:           req.ProductID,
		StockRatio:          stockRatio(req.StockRatio),

		BaseModel: admin.BaseModel{
			Status:          "Active",
			CreatedUsername: username,
			UpdatedUsername: username,
		},
	}

	err := u.repo.Create(variant)
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(variant.ID)
}

func (u *materialComponentVariantUsecase) Update(
	id uint,
	req dto.MaterialComponentVariantRequest,
	username string,
) (*entity.MaterialComponentVariant, error) {

	variant, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if err := u.validateProduct(req.ProductID); err != nil {
		return nil, err
	}

	variant.Specification = req.Specification
	variant.Length = req.Length
	variant.Width = req.Width
	variant.Thickness = req.Thickness
	variant.Unit = req.Unit
	variant.UnitPrice = req.UnitPrice
	variant.Remark = req.Remark
	variant.ProductID = req.ProductID
	variant.StockRatio = stockRatio(req.StockRatio)
	if req.Status != "" {
		variant.Status = req.Status
	}

	variant.UpdatedUsername = username
	variant.UpdatedAt = time.Now()

	err = u.repo.Update(variant)
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(variant.ID)
}

func (u *materialComponentVariantUsecase) Delete(
	id uint,
) error {
	return u.repo.Delete(id)
}
