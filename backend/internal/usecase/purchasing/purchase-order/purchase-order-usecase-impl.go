package purchase_order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/purchasing/purchase-order"
	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	cashoutEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/cashout"
	productEntity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/purchasing/purchase-order"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/purchasing/purchase-order"
)

type purchaseOrderUsecase struct {
	repository repository.PurchaseOrderRepository
}

func NewPurchaseOrderUsecase(
	repository repository.PurchaseOrderRepository,
) PurchaseOrderUsecase {
	return &purchaseOrderUsecase{
		repository: repository,
	}
}

// =========================
// GET ALL
// =========================

func (u *purchaseOrderUsecase) GetAll(
	ctx context.Context,
) ([]dto.PurchaseOrderResponse, error) {

	purchaseOrders, err := u.repository.FindAll()
	if err != nil {
		return nil, err
	}

	paid, err := u.repository.FindPaidIDs()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.PurchaseOrderResponse, 0, len(purchaseOrders))

	for _, po := range purchaseOrders {

		items, err := u.repository.FindItems(uint(po.ID))
		if err != nil {
			return nil, err
		}

		response := mapPurchaseOrderResponse(po)
		response.Total = calculateTotal(items)
		response.IsPaid = paid[po.ID]

		responses = append(responses, response)
	}

	return responses, nil
}

// =========================
// GET BY ID
// =========================

func (u *purchaseOrderUsecase) GetByID(
	ctx context.Context,
	id int,
) (*dto.PurchaseOrderResponse, error) {

	if id <= 0 {
		return nil, errors.New("invalid purchase order id")
	}

	po, err := u.repository.FindByID(uint(id))
	if err != nil {
		return nil, err
	}

	items, err := u.repository.FindItems(uint(id))
	if err != nil {
		return nil, err
	}

	paid, err := u.repository.FindPaidIDs()
	if err != nil {
		return nil, err
	}

	response := mapPurchaseOrderResponse(*po)
	response.Total = calculateTotal(items)
	response.IsPaid = paid[po.ID]

	return &response, nil
}

// =========================
// GET ITEMS
// =========================

func (u *purchaseOrderUsecase) GetItems(
	ctx context.Context,
	id int,
) ([]dto.PurchaseOrderItemResponse, error) {

	if id <= 0 {
		return nil, errors.New("invalid purchase order id")
	}

	items, err := u.repository.FindItems(uint(id))
	if err != nil {
		return nil, err
	}

	products, err := u.repository.FindProducts(items)
	if err != nil {
		return nil, err
	}

	received, err := u.repository.FindReceivedQuantities(uint(id))
	if err != nil {
		return nil, err
	}

	responses := make(
		[]dto.PurchaseOrderItemResponse,
		0,
		len(items),
	)

	for _, item := range items {
		responses = append(
			responses,
			dto.PurchaseOrderItemResponse{
				ID:              item.ID,
				PurchaseOrderID: item.PurchaseOrderID,
				ProductID:       item.ProductID,
				ProductName:     item.ProductName,
				Brand:           item.Brand,
				Quantity:        item.Quantity,
				UnitPrice:       item.UnitPrice,
				Subtotal:        item.Subtotal,
				Remark:          item.Remark,

				Unit:             products[item.ProductID].Unit,
				IsStocked:        products[item.ProductID].IsStocked,
				PackSize:         products[item.ProductID].PackSize,
				StockUnit:        products[item.ProductID].StockUnit(),
				ReceivedQuantity: received[item.ID],
			},
		)
	}

	return responses, nil
}

// =========================
// CREATE
// =========================

func (u *purchaseOrderUsecase) Create(
	ctx context.Context,
	req dto.CreatePurchaseOrderRequest,
) (*dto.PurchaseOrderResponse, error) {

	if strings.TrimSpace(req.VendorName) == "" {
		return nil, errors.New("vendor_name is required")
	}

	if len(req.Items) == 0 {
		return nil, errors.New(
			"purchase order must have at least one item",
		)
	}

	orderDate, err := time.Parse(
		"2006-01-02",
		req.OrderDate,
	)
	if err != nil {
		return nil, errors.New(
			"invalid order_date format, use YYYY-MM-DD",
		)
	}

	documentNo := req.DocumentNo

	if documentNo == "" {
		documentNo = fmt.Sprintf(
			"PO-%s",
			time.Now().Format("20060102-150405"),
		)
	}

	po := &entity.PurchaseOrder{
		DocumentName: "Purchase Order",
		DocumentNo:   documentNo,
		VendorName:   req.VendorName,
		OrderDate:    orderDate,
		Status:       entity.StatusDraft,
		Remark:       req.Remark,
	}

	items := make(
		[]entity.PurchaseOrderItem,
		0,
		len(req.Items),
	)

	for _, item := range req.Items {

		if item.ProductID <= 0 {
			return nil, errors.New(
				"product_id is required",
			)
		}

		if item.Quantity <= 0 {
			return nil, errors.New(
				"quantity must be greater than 0",
			)
		}

		if item.UnitPrice < 0 {
			return nil, errors.New(
				"unit_price cannot be negative",
			)
		}

		items = append(
			items,
			entity.PurchaseOrderItem{
				ProductID:   item.ProductID,
				ProductName: item.ProductName,
				Brand:       item.Brand,
				Quantity:    item.Quantity,
				UnitPrice:   item.UnitPrice,
				Subtotal:    item.Quantity * item.UnitPrice,
				Remark:      item.Remark,
			},
		)
	}

	err = u.repository.Create(po, items, req.RequestIDs)
	if err != nil {
		return nil, err
	}

	// Hitung total berdasarkan item yang baru dibuat
	response := mapPurchaseOrderResponse(*po)
	response.Total = calculateTotal(items)

	return &response, nil
}

// =========================
// UPDATE
// =========================

func (u *purchaseOrderUsecase) Update(
	ctx context.Context,
	id int,
	req dto.UpdatePurchaseOrderRequest,
) (*dto.PurchaseOrderResponse, error) {

	if id <= 0 {
		return nil, errors.New(
			"invalid purchase order id",
		)
	}

	if strings.TrimSpace(req.VendorName) == "" {
		return nil, errors.New(
			"vendor_name is required",
		)
	}

	if len(req.Items) == 0 {
		return nil, errors.New(
			"purchase order must have at least one item",
		)
	}

	orderDate, err := time.Parse(
		"2006-01-02",
		req.OrderDate,
	)
	if err != nil {
		return nil, errors.New(
			"invalid order_date format, use YYYY-MM-DD",
		)
	}

	items := make(
		[]entity.PurchaseOrderItem,
		0,
		len(req.Items),
	)

	for _, item := range req.Items {

		if item.ProductID <= 0 {
			return nil, errors.New(
				"product_id is required",
			)
		}

		if item.Quantity <= 0 {
			return nil, errors.New(
				"quantity must be greater than 0",
			)
		}

		if item.UnitPrice < 0 {
			return nil, errors.New(
				"unit_price cannot be negative",
			)
		}

		items = append(
			items,
			entity.PurchaseOrderItem{
				ProductID:   item.ProductID,
				ProductName: item.ProductName,
				Brand:       item.Brand,
				Quantity:    item.Quantity,
				UnitPrice:   item.UnitPrice,
				Subtotal:    item.Quantity * item.UnitPrice,
				Remark:      item.Remark,
			},
		)
	}

	err = u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusDraft {
			return errors.New("hanya dokumen draft yang bisa diedit")
		}

		if req.DocumentNo != "" {
			po.DocumentNo = req.DocumentNo
		}
		po.VendorName = req.VendorName
		po.OrderDate = orderDate
		po.Remark = req.Remark

		if err := tx.Save(po); err != nil {
			return err
		}

		return tx.ReplaceItems(po.ID, items)
	})
	if err != nil {
		return nil, err
	}

	return u.GetByID(ctx, id)
}

// =========================
// SUBMIT
// =========================

const quantityTolerance = 1e-6

// allReceived menandakan semua barang stok di PO sudah diterima penuh.
// Baris jasa seperti ongkos kirim tidak perlu diterima.
func allReceived(
	items []entity.PurchaseOrderItem,
	products map[int]productEntity.MasterProduct,
	received map[int]float64,
) bool {
	for _, item := range items {
		if products[item.ProductID].IsStocked &&
			received[item.ID] < item.Quantity-quantityTolerance {
			return false
		}
	}
	return true
}

// recordPayment mencatat total PO sebagai satu baris kas keluar.
func recordPayment(
	tx repository.PurchaseOrderTx,
	po *entity.PurchaseOrder,
	req dto.PurchaseOrderPaymentRequest,
	username string,
) error {
	date, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return errors.New("format tanggal bayar tidak valid")
	}

	paid, err := tx.IsPaid(po.ID)
	if err != nil {
		return err
	}
	if paid {
		return errors.New("pembayaran dokumen ini sudah dicatat di kas keluar")
	}

	items, err := tx.FindItems(uint(po.ID))
	if err != nil {
		return err
	}

	total := calculateTotal(items)
	if total <= 0 {
		return errors.New("total dokumen nol, tidak ada yang perlu dicatat")
	}

	return tx.CreateCashOut(&cashoutEntity.CashOut{
		Category:        "Bahan Baku",
		Description:     "Pembelian " + po.DocumentNo,
		Qty:             1,
		UnitPrice:       total,
		Amount:          total,
		Vendor:          po.VendorName,
		PaymentMethod:   req.PaymentMethod,
		Date:            date,
		PurchaseOrderID: &po.ID,
		BaseModel: shared.BaseModel{
			Status:          "Active",
			CreatedUsername: username,
			UpdatedUsername: username,
		},
	})
}

// Submit mengubah draft menjadi ordered dan, kalau diminta, langsung mencatat
// pembayarannya ke kas keluar dalam transaksi yang sama.
func (u *purchaseOrderUsecase) Submit(
	ctx context.Context,
	id int,
	req dto.SubmitPurchaseOrderRequest,
	username string,
) error {
	return u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusDraft {
			return errors.New("hanya dokumen draft yang bisa di-submit")
		}

		items, err := tx.FindItems(uint(po.ID))
		if err != nil {
			return err
		}

		products, err := tx.FindProducts(items)
		if err != nil {
			return err
		}

		po.Status = entity.StatusOrdered
		if allReceived(items, products, nil) {
			po.Status = entity.StatusReceived
		}

		if err := tx.Save(po); err != nil {
			return err
		}

		if req.Payment == nil {
			return nil
		}

		return recordPayment(tx, po, *req.Payment, username)
	})
}

// =========================
// PAYMENT
// =========================

func (u *purchaseOrderUsecase) Pay(
	ctx context.Context,
	id int,
	req dto.PurchaseOrderPaymentRequest,
	username string,
) error {
	return u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status == entity.StatusDraft || po.Status == entity.StatusCancelled {
			return errors.New("dokumen draft atau batal tidak bisa dibayar")
		}

		return recordPayment(tx, po, req, username)
	})
}

// =========================
// RECEIVE
// =========================

func (u *purchaseOrderUsecase) GetReceipts(ctx context.Context) ([]entity.GoodsReceipt, error) {
	return u.repository.FindReceipts()
}

func (u *purchaseOrderUsecase) Receive(
	ctx context.Context,
	id int,
	req dto.GoodsReceiptRequest,
	username string,
) (*entity.GoodsReceipt, error) {
	date, err := time.Parse("2006-01-02", req.ReceivedDate)
	if err != nil {
		return nil, errors.New("format tanggal terima tidak valid")
	}

	receipt := &entity.GoodsReceipt{
		PurchaseOrderID: id,
		ReceivedDate:    date,
		Remark:          req.Remark,
		CreatedUsername: username,
	}

	err = u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusOrdered {
			return errors.New("hanya dokumen yang sedang dipesan yang bisa diterima")
		}

		items, err := tx.FindItems(uint(po.ID))
		if err != nil {
			return err
		}

		products, err := tx.FindProducts(items)
		if err != nil {
			return err
		}

		received, err := tx.FindReceivedQuantities(uint(po.ID))
		if err != nil {
			return err
		}

		itemByID := make(map[int]entity.PurchaseOrderItem, len(items))
		for _, item := range items {
			itemByID[item.ID] = item
		}

		for _, line := range req.Items {
			item, ok := itemByID[line.PurchaseOrderItemID]
			if !ok {
				return errors.New("ada barang yang bukan bagian dari dokumen ini")
			}

			if !products[item.ProductID].IsStocked {
				return fmt.Errorf("%s bukan barang stok", item.ProductName)
			}

			remaining := item.Quantity - received[item.ID]
			if line.Quantity > remaining+quantityTolerance {
				return fmt.Errorf(
					"jumlah %s melebihi sisa pesanan (%g)",
					item.ProductName, max(remaining, 0),
				)
			}

			received[item.ID] += line.Quantity
			receipt.Items = append(receipt.Items, entity.GoodsReceiptItem{
				PurchaseOrderItemID: item.ID,
				ProductID:           item.ProductID,
				ProductName:         item.ProductName,
				Quantity:            line.Quantity,
				PackSize:            products[item.ProductID].PackSize,
			})
		}

		if err := tx.CreateReceipt(receipt); err != nil {
			return err
		}

		if allReceived(items, products, received) {
			po.Status = entity.StatusReceived
			return tx.Save(po)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return receipt, nil
}

// =========================
// CLOSE / CANCEL
// =========================

// Close menutup PO yang sisa barangnya tidak akan datang.
func (u *purchaseOrderUsecase) Close(ctx context.Context, id int) error {
	return u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusOrdered {
			return errors.New("hanya dokumen yang sedang dipesan yang bisa ditutup")
		}

		received, err := tx.FindReceivedQuantities(uint(po.ID))
		if err != nil {
			return err
		}
		if len(received) == 0 {
			return errors.New("belum ada barang yang diterima, batalkan saja dokumennya")
		}

		po.Status = entity.StatusClosed
		return tx.Save(po)
	})
}

func (u *purchaseOrderUsecase) Cancel(ctx context.Context, id int) error {
	return u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusOrdered {
			return errors.New("hanya dokumen yang sedang dipesan yang bisa dibatalkan")
		}

		received, err := tx.FindReceivedQuantities(uint(po.ID))
		if err != nil {
			return err
		}
		if len(received) > 0 {
			return errors.New("sebagian barang sudah diterima, tutup saja dokumennya")
		}

		paid, err := tx.IsPaid(po.ID)
		if err != nil {
			return err
		}
		if paid {
			return errors.New("hapus dulu pembayarannya di Arus Kas Keluar sebelum membatalkan")
		}

		if err := tx.ReleaseRequests(po.ID); err != nil {
			return err
		}

		po.Status = entity.StatusCancelled
		return tx.Save(po)
	})
}

// =========================
// DELETE
// =========================

func (u *purchaseOrderUsecase) Delete(
	ctx context.Context,
	id int,
) error {
	return u.repository.Mutate(uint(id), func(tx repository.PurchaseOrderTx, po *entity.PurchaseOrder) error {
		if po.Status != entity.StatusDraft {
			return errors.New("hanya dokumen draft yang bisa dihapus")
		}

		return tx.Delete(po.ID)
	})
}

// =========================
// CALCULATE TOTAL
// =========================

func calculateTotal(
	items []entity.PurchaseOrderItem,
) float64 {

	var total float64

	for _, item := range items {
		total += item.Subtotal
	}

	return total
}

// =========================
// MAPPER
// =========================

func mapPurchaseOrderResponse(
	po entity.PurchaseOrder,
) dto.PurchaseOrderResponse {

	return dto.PurchaseOrderResponse{
		ID:           po.ID,
		DocumentName: po.DocumentName,
		DocumentNo:   po.DocumentNo,
		VendorName:   po.VendorName,
		OrderDate:    po.OrderDate.Format("2006-01-02"),
		Status:       po.Status,
		Remark:       po.Remark,
		CreatedAt:    po.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    po.UpdatedAt.Format(time.RFC3339),
	}
}
