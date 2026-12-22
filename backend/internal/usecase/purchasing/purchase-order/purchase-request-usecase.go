package purchase_order

import (
	"errors"
	"fmt"
	"strings"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/purchasing/purchase-order"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/purchasing/purchase-order"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/purchasing/purchase-order"
)

type PurchaseRequestUsecase interface {
	GetAll() ([]dto.PurchaseRequestResponse, error)
	GetForPainter() ([]dto.PurchaseRequestResponse, error)
	Create(req dto.CreatePurchaseRequest, username string) error
	Link(id uint, productID int) error
	Reject(id uint, reason string) error
	DeleteOwn(id uint, username string) error
}

type purchaseRequestUsecase struct {
	repo repository.PurchaseRequestRepository
}

func NewPurchaseRequestUsecase(repo repository.PurchaseRequestRepository) PurchaseRequestUsecase {
	return &purchaseRequestUsecase{repo: repo}
}

func (u *purchaseRequestUsecase) GetAll() ([]dto.PurchaseRequestResponse, error) {
	return u.repo.FindAll()
}

// GetForPainter tanpa harga dan dokumen pembelian. Permintaan pelukis lain ikut
// tampil supaya barang yang sama tidak diajukan dua kali.
func (u *purchaseRequestUsecase) GetForPainter() ([]dto.PurchaseRequestResponse, error) {
	requests, err := u.repo.FindAll()
	for i := range requests {
		requests[i].PurchaseOrderID = nil
		requests[i].DocumentNo = ""
		requests[i].LastPrice = nil
	}
	return requests, err
}

func (u *purchaseRequestUsecase) Create(req dto.CreatePurchaseRequest, username string) error {
	name := strings.TrimSpace(req.ItemName)

	if req.ProductID != nil {
		product, err := u.findBuyable(*req.ProductID)
		if err != nil {
			return err
		}
		name = product.Name
	} else if name == "" {
		return errors.New("pilih barang atau tulis nama barangnya")
	}

	return u.repo.Create(&entity.PurchaseRequest{
		ProductID:       req.ProductID,
		ItemName:        name,
		Quantity:        req.Quantity,
		Note:            strings.TrimSpace(req.Note),
		CreatedUsername: username,
	})
}

func (u *purchaseRequestUsecase) findBuyable(productID int) (*productEntity.MasterProduct, error) {
	product, err := u.repo.FindProduct(productID)
	if err != nil {
		return nil, err
	}
	if !product.IsActive || !product.IsStocked {
		return nil, fmt.Errorf("%s bukan barang gudang yang aktif", product.Name)
	}
	return product, nil
}

// Link menghubungkan barang yang ditulis sendiri oleh pelukis ke Master Data,
// supaya bisa dimasukkan ke PO.
func (u *purchaseRequestUsecase) Link(id uint, productID int) error {
	product, err := u.findBuyable(productID)
	if err != nil {
		return err
	}
	return u.repo.Link(id, product)
}

func (u *purchaseRequestUsecase) Reject(id uint, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return errors.New("alasan penolakan wajib diisi")
	}
	return u.repo.Reject(id, reason)
}

func (u *purchaseRequestUsecase) DeleteOwn(id uint, username string) error {
	return u.repo.DeleteOwn(id, username)
}
