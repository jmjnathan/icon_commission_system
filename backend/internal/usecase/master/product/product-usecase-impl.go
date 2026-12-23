package product

import (
	"context"
	"errors"
	"strings"
	"time"

	productDto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/master/product"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master/product"
)

type productUsecase struct {
	repository repository.ProductRepository
}

func NewProductUsecase(
	repository repository.ProductRepository,
) ProductUsecase {
	return &productUsecase{
		repository: repository,
	}
}

func (u *productUsecase) GetAll(
	ctx context.Context,
) ([]productDto.ProductResponse, error) {

	products, err := u.repository.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make(
		[]productDto.ProductResponse,
		0,
		len(products),
	)

	for _, product := range products {
		responses = append(
			responses,
			mapProductResponse(product),
		)
	}

	return responses, nil
}

func (u *productUsecase) GetByID(
	ctx context.Context,
	id int,
) (*productDto.ProductResponse, error) {

	if id <= 0 {
		return nil, errors.New("invalid product id")
	}

	product, err := u.repository.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	response := mapProductResponse(*product)

	return &response, nil
}

func (u *productUsecase) Search(
	ctx context.Context,
	keyword string,
) ([]productDto.ProductResponse, error) {

	keyword = strings.TrimSpace(keyword)

	if keyword == "" {
		return []productDto.ProductResponse{}, nil
	}

	products, err := u.repository.Search(keyword)
	if err != nil {
		return nil, err
	}

	responses := make(
		[]productDto.ProductResponse,
		0,
		len(products),
	)

	for _, product := range products {
		responses = append(
			responses,
			mapProductResponse(product),
		)
	}

	return responses, nil
}

func (u *productUsecase) Create(
	ctx context.Context,
	req productDto.CreateProductRequest,
) (*productDto.ProductResponse, error) {

	name := strings.TrimSpace(req.Name)
	unit := strings.TrimSpace(req.Unit)

	if name == "" {
		return nil, errors.New("product name is required")
	}

	if unit == "" {
		return nil, errors.New("product unit is required")
	}

	product := &entity.MasterProduct{
		Name:        name,
		Unit:        unit,
		Description: req.Description,
		IsActive:    true,
		IsStocked:   req.IsStocked == nil || *req.IsStocked,
		MinStock:    req.MinStock,
	}
	if err := applyStockRole(product, stockSettings{
		role: req.StockRole, fabricWidth: req.FabricWidth, packSize: req.PackSize,
		materialID: req.MaterialID, boardLength: req.BoardLength, boardWidth: req.BoardWidth,
	}); err != nil {
		return nil, err
	}

	err := u.repository.Create(product)
	if err != nil {
		return nil, err
	}

	response := mapProductResponse(*product)

	return &response, nil
}

func (u *productUsecase) Update(
	ctx context.Context,
	id int,
	req productDto.UpdateProductRequest,
) (*productDto.ProductResponse, error) {

	if id <= 0 {
		return nil, errors.New("invalid product id")
	}

	product, err := u.repository.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	unit := strings.TrimSpace(req.Unit)

	if name == "" {
		return nil, errors.New("product name is required")
	}

	if unit == "" {
		return nil, errors.New("product unit is required")
	}

	if req.IsStocked != nil && *req.IsStocked != product.IsStocked {
		if !*req.IsStocked {
			used, err := u.repository.IsUsedInStock(uint(id))
			if err != nil {
				return nil, err
			}
			if used {
				return nil, errors.New("produk ini sudah dipakai di gudang, jadi harus tetap barang stok")
			}
		}
		product.IsStocked = *req.IsStocked
	}

	product.MinStock = req.MinStock
	product.Name = name
	product.Unit = unit
	product.Description = req.Description
	product.IsActive = req.IsActive

	previousRole, previousUnit := product.StockRole, product.StockUnit()
	if err := applyStockRole(product, stockSettings{
		role: req.StockRole, fabricWidth: req.FabricWidth, packSize: req.PackSize,
		materialID: req.MaterialID, boardLength: req.BoardLength, boardWidth: req.BoardWidth,
	}); err != nil {
		return nil, err
	}

	// Jumlah yang sudah tercatat tidak boleh berubah arti, misalnya dari pak
	// menjadi lembar.
	if product.StockRole != previousRole && product.StockUnit() != previousUnit {
		used, err := u.repository.IsUsedInStock(uint(id))
		if err != nil {
			return nil, err
		}
		if used {
			return nil, errors.New("produk ini sudah punya catatan stok dengan satuan " + previousUnit + ", buat produk baru untuk kegunaan ini")
		}
	}

	err = u.repository.Update(product)
	if err != nil {
		return nil, err
	}

	response := mapProductResponse(*product)

	return &response, nil
}

func (u *productUsecase) Delete(
	ctx context.Context,
	id int,
) error {

	if id <= 0 {
		return errors.New("invalid product id")
	}

	_, err := u.repository.FindByID(uint(id))
	if err != nil {
		return err
	}

	used, err := u.repository.IsUsed(uint(id))
	if err != nil {
		return err
	}
	if used {
		return errors.New("produk sudah dipakai di transaksi, ubah statusnya menjadi non-aktif saja")
	}

	return u.repository.Delete(uint(id))
}

type stockSettings struct {
	role                    string
	fabricWidth, packSize   float64
	materialID              *uint
	boardLength, boardWidth float64
}

// applyStockRole mengisi kegunaan barang beserta satuan yang dipakai untuk
// menghitung stoknya.
func applyStockRole(product *entity.MasterProduct, s stockSettings) error {
	if s.role != "" && !product.IsStocked {
		return errors.New("barang yang dipakai di papan kerja harus barang stok")
	}

	product.StockRole = s.role
	product.FabricWidth = 0
	product.PackSize = 1
	product.MaterialID = nil
	product.BoardLength, product.BoardWidth = 0, 0

	if entity.IsFabric(s.role) {
		if s.fabricWidth <= 0 {
			return errors.New("lebar kain wajib diisi")
		}
		product.FabricWidth = s.fabricWidth
		product.Unit = "meter"
	}
	if s.role == entity.RoleGoldLeaf {
		if s.packSize <= 0 {
			return errors.New("isi per pak wajib diisi")
		}
		product.PackSize = s.packSize
	}
	if s.role == entity.RoleWood {
		if s.materialID == nil || s.boardLength <= 0 || s.boardWidth <= 0 {
			return errors.New("bahan media dan ukuran papan wajib diisi")
		}
		product.MaterialID = s.materialID
		product.BoardLength, product.BoardWidth = s.boardLength, s.boardWidth
	}
	return nil
}

func mapProductResponse(
	product entity.MasterProduct,
) productDto.ProductResponse {

	return productDto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Unit:        product.Unit,
		Description: product.Description,
		IsActive:    product.IsActive,
		IsStocked:   product.IsStocked,
		MinStock:    product.MinStock,
		StockRole:   product.StockRole,
		FabricWidth: product.FabricWidth,
		PackSize:    product.PackSize,
		MaterialID:  product.MaterialID,
		BoardLength: product.BoardLength,
		BoardWidth:  product.BoardWidth,
		CreatedAt:   product.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   product.UpdatedAt.Format(time.RFC3339),
	}
}
