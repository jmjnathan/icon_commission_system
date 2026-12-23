package commission

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
	masterRepo "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/master"
	"gorm.io/gorm"
)

// ErrHasPayments dikembalikan saat menghapus commission yang sudah dibayar.
var ErrHasPayments = errors.New("pesanan yang sudah punya pembayaran tidak bisa dihapus")

// ErrInProduction dikembalikan saat menghapus commission yang sudah dikerjakan.
var ErrInProduction = errors.New("pesanan yang sudah dikerjakan tidak bisa dihapus, batalkan saja")

const (
	statusPending    = "pending"
	statusInProgress = "in_progress"
	statusCompleted  = "completed"
	statusDelivered  = "delivered"
	statusCancelled  = "cancelled"
)

// Status boleh mundur satu langkah untuk memperbaiki salah klik.
// Pesanan yang sudah batal tidak bisa diaktifkan lagi.
var allowedTransitions = map[string][]string{
	statusPending:    {statusInProgress, statusCancelled},
	statusInProgress: {statusPending, statusCompleted, statusCancelled},
	statusCompleted:  {statusInProgress, statusDelivered, statusCancelled},
	statusDelivered:  {statusCompleted},
}

// usesMaterials menandakan bahan pesanan sudah keluar dari gudang.
func usesMaterials(status string) bool {
	return status == statusInProgress || status == statusCompleted || status == statusDelivered
}

type CommissionUsecase interface {
	GetAll() ([]entity.Commission, error)
	GetByID(id uint) (*entity.Commission, error)
	GetProgress(id uint) ([]entity.CommissionProgress, error)
	AddProgress(id uint, req dto.CommissionProgressRequest, username string, asPainter bool) (*entity.CommissionProgress, error)
	DeleteProgress(id, progressID uint) error
	DeleteOwnProgress(id, progressID uint, username string) error
	GetPainterOrders(painter string) ([]dto.PainterOrderResponse, error)
	AssignPainter(itemID uint, painter string) error
	StartOrder(id uint, username string) error
	CancelStart(id uint, username string) error
	UpdateShipping(id uint, req dto.CommissionShippingRequest, username string) (*entity.Commission, error)
	Share(id uint) (string, error)
	Unshare(id uint) error
	GetPublicTracking(token string) (*dto.PublicTrackingResponse, error)
	Create(req dto.CommissionRequest, username string) (*entity.Commission, error)
	Update(id uint, req dto.CommissionRequest, username string) (*entity.Commission, error)
	UpdateStatus(id uint, req dto.CommissionStatusRequest, username string) (*entity.Commission, error)
	Delete(id uint) error
	MoveStep(itemID uint, step, status, username string) error
	AddGoldLeaf(itemID uint, req dto.GoldLeafRequest, username string) error
	DeleteGoldLeaf(itemID, usageID uint, username string) error
	RequestRevision(token string, req dto.RevisionRequest) error
	ApproveItem(token string, itemID uint) error
	CompleteRevision(id, revisionID uint, username string) error
	SetRevisionFee(id, revisionID uint, fee float64, username string) (*entity.Commission, error)
	DeleteRevision(id, revisionID uint, username string) (*entity.Commission, error)
	AddPayment(commissionID uint, req dto.CommissionPaymentRequest, username string) (*entity.Commission, error)
	DeletePayment(commissionID, paymentID uint, username string) (*entity.Commission, error)
}

type commissionUsecase struct {
	repo        repository.CommissionRepository
	variantRepo masterRepo.MaterialComponentVariantRepository
	sizeRepo    masterRepo.MasterSizeRepository
}

func NewCommissionUsecase(
	repo repository.CommissionRepository,
	variantRepo masterRepo.MaterialComponentVariantRepository,
	sizeRepo masterRepo.MasterSizeRepository,
) CommissionUsecase {
	return &commissionUsecase{repo: repo, variantRepo: variantRepo, sizeRepo: sizeRepo}
}

// newMaterial menyalin harga dan hubungan gudang dari master, supaya biaya
// pesanan lama tidak ikut berubah saat master diperbarui.
func newMaterial(
	variantRepo masterRepo.MaterialComponentVariantRepository,
	req dto.CommissionItemMaterialRequest,
	username string,
) (entity.CommissionItemMaterial, error) {
	variant, err := variantRepo.FindByID(req.MaterialComponentVariantID)
	if err != nil {
		return entity.CommissionItemMaterial{}, fmt.Errorf(
			"komponen bahan #%d tidak ditemukan",
			req.MaterialComponentVariantID,
		)
	}

	return entity.CommissionItemMaterial{
		MaterialComponentVariantID: variant.ID,
		Quantity:                   req.Quantity,
		UnitPrice:                  variant.UnitPrice,
		TotalCost:                  req.Quantity * variant.UnitPrice,
		Remark:                     req.Remark,
		ProductID:                  variant.ProductID,
		StockRatio:                 variant.StockRatio,
		BaseModel: shared.BaseModel{
			Status:          "active",
			CreatedUsername: username,
			UpdatedUsername: username,
		},
	}, nil
}

func priceIf(chosen bool, price *float64) *float64 {
	if !chosen {
		return nil
	}
	return price
}

// buildItems memakai harga lama untuk bahan yang sudah ada di existing.
func (u *commissionUsecase) buildItems(
	reqItems []dto.CommissionItemRequest,
	existing []entity.CommissionItemMaterial,
	username string,
) ([]entity.CommissionItem, float64, error) {
	var items []entity.CommissionItem
	var subtotal float64

	for _, i := range reqItems {
		if err := u.checkSize(i); err != nil {
			return nil, 0, err
		}

		if err := u.checkPainter(i.Painter); err != nil {
			return nil, 0, err
		}

		if i.SizeID != nil {
			i.CustomLength, i.CustomWidth = 0, 0
		}

		var materials []entity.CommissionItemMaterial

		for _, m := range i.Materials {
			index := slices.IndexFunc(existing, func(old entity.CommissionItemMaterial) bool {
				return m.ID != 0 && old.ID == m.ID &&
					old.MaterialComponentVariantID == m.MaterialComponentVariantID
			})

			if index >= 0 {
				material := existing[index]
				material.ID = 0
				material.Quantity = m.Quantity
				material.TotalCost = m.Quantity * material.UnitPrice
				material.Remark = m.Remark
				material.UpdatedUsername = username
				materials = append(materials, material)
				continue
			}

			material, err := newMaterial(u.variantRepo, m, username)
			if err != nil {
				return nil, 0, err
			}
			materials = append(materials, material)
		}

		items = append(items, entity.CommissionItem{
			ID:         i.ID,
			SaintID:    i.SaintID,
			SizeID:     i.SizeID,
			MaterialID: i.MaterialID,
			StyleID:    i.StyleID,
			Price:      i.Price,
			Notes:      i.Notes,
			Materials:  materials,

			CustomLength: i.CustomLength,
			CustomWidth:  i.CustomWidth,
			GoldLeaf:     i.GoldLeaf,
			RaisedBorder: i.RaisedBorder,
			Hook:         i.Hook,
			BackCover:    i.BackCover,

			PainterUsername: i.Painter,

			GoldLeafPrice:     priceIf(i.GoldLeaf, i.GoldLeafPrice),
			RaisedBorderPrice: priceIf(i.RaisedBorder, i.RaisedBorderPrice),
			BackMotifPrice:    priceIf(i.BackCover == backCoverMotif, i.BackMotifPrice),
		})
		subtotal += i.Price
	}

	return items, subtotal, nil
}

func calculateTotalPrice(subtotal float64, discountType string, discountValue float64) (float64, error) {
	var discount float64

	switch discountType {
	case "percent":
		if discountValue > 100 {
			return 0, errors.New("diskon tidak boleh lebih dari 100%")
		}
		discount = subtotal * discountValue / 100
	case "fixed":
		discount = discountValue
	}

	// Dibulatkan ke rupiah supaya tagihan bisa dilunasi pas.
	return math.Round(max(subtotal-discount, 0)), nil
}

// applyTotal menghitung ulang total tagihan dan status lunasnya. Payments harus
// sudah dimuat.
func applyTotal(commission *entity.Commission) error {
	discounted, err := calculateTotalPrice(commission.Subtotal, commission.DiscountType, commission.DiscountValue)
	if err != nil {
		return err
	}

	total := discounted + commission.RevisionFee
	paid := sumPayments(commission.Payments)
	if total < paid {
		return fmt.Errorf("total baru lebih kecil dari yang sudah dibayar (Rp %.0f)", paid)
	}

	commission.TotalPrice = total
	commission.PaymentStatus = paymentStatus(total, paid)
	return nil
}

func sumPayments(payments []entity.CommissionPayment) float64 {
	var total float64
	for _, p := range payments {
		total += p.Amount
	}
	return total
}

func paymentStatus(totalPrice, totalPaid float64) string {
	switch {
	case totalPaid >= totalPrice:
		return "paid"
	case totalPaid > 0:
		return "partial"
	default:
		return "unpaid"
	}
}

func (u *commissionUsecase) GetAll() ([]entity.Commission, error) {
	return u.repo.FindAll()
}

func (u *commissionUsecase) GetByID(id uint) (*entity.Commission, error) {
	return u.repo.FindByID(id)
}

func buildPhotos(urls []string) []entity.CommissionPhoto {
	var photos []entity.CommissionPhoto
	for _, url := range urls {
		photos = append(photos, entity.CommissionPhoto{FileURL: url})
	}
	return photos
}

func (u *commissionUsecase) Create(req dto.CommissionRequest, username string) (*entity.Commission, error) {
	deadline, err := time.Parse("2006-01-02", req.Deadline)
	if err != nil {
		return nil, err
	}

	items, subtotal, err := u.buildItems(req.Items, nil, username)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].ID = 0
	}

	totalPrice, err := calculateTotalPrice(subtotal, req.DiscountType, req.DiscountValue)
	if err != nil {
		return nil, err
	}

	newCommission := &entity.Commission{
		ClientID:      req.ClientID,
		OrderDate:     time.Now(),
		Deadline:      deadline,
		Notes:         req.Notes,
		Status:        statusPending,
		Subtotal:      subtotal,
		DiscountType:  req.DiscountType,
		DiscountValue: req.DiscountValue,
		TotalPrice:    totalPrice,
		PaymentStatus: paymentStatus(totalPrice, 0),
		Items:         items,
		Photos:        buildPhotos(req.PhotoUrls),
		BaseModel: shared.BaseModel{
			Status:          "Active",
			CreatedUsername: username,
			UpdatedUsername: username,
		},
	}

	if err := u.repo.Create(newCommission); err != nil {
		return nil, err
	}

	return u.repo.FindByID(newCommission.ID)
}

func (u *commissionUsecase) AddPayment(commissionID uint, req dto.CommissionPaymentRequest, username string) (*entity.Commission, error) {
	paidAt, err := paymentDate(req.PaidAt, time.Now())
	if err != nil {
		return nil, err
	}

	err = u.repo.Mutate(commissionID, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status == statusCancelled {
			return errors.New("pesanan sudah dibatalkan")
		}

		paid := sumPayments(commission.Payments)

		if remaining := commission.TotalPrice - paid; req.Amount > remaining {
			return fmt.Errorf("jumlah bayar melebihi sisa tagihan (Rp %.0f)", max(remaining, 0))
		}

		if err := tx.CreatePayment(&entity.CommissionPayment{
			CommissionID:    commissionID,
			Amount:          req.Amount,
			PaymentType:     req.PaymentType,
			Method:          req.Method,
			PaidAt:          paidAt,
			Notes:           req.Notes,
			CreatedUsername: username,
		}); err != nil {
			return err
		}

		commission.PaymentStatus = paymentStatus(commission.TotalPrice, paid+req.Amount)
		commission.UpdatedUsername = username

		return tx.SaveHeader(commission)
	})
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(commissionID)
}

// Update mengganti seluruh isi pesanan: item, bahan, diskon, dan foto.
// Foto dibiarkan kalau photo_urls tidak dikirim.
func (u *commissionUsecase) Update(id uint, req dto.CommissionRequest, username string) (*entity.Commission, error) {
	deadline, err := time.Parse("2006-01-02", req.Deadline)
	if err != nil {
		return nil, err
	}

	err = u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status == statusCancelled {
			return errors.New("pesanan yang sudah dibatalkan tidak bisa diedit")
		}

		materials, err := tx.FindMaterials(id)
		if err != nil {
			return err
		}

		items, subtotal, err := u.buildItems(req.Items, materials, username)
		if err != nil {
			return err
		}

		commission.ClientID = req.ClientID
		commission.Deadline = deadline
		commission.Notes = req.Notes
		commission.Subtotal = subtotal
		commission.DiscountType = req.DiscountType
		commission.DiscountValue = req.DiscountValue
		commission.UpdatedUsername = username

		if err := applyTotal(commission); err != nil {
			return err
		}

		if err := tx.SaveHeader(commission); err != nil {
			return err
		}

		previous, err := tx.FindItems(id)
		if err != nil {
			return err
		}
		finishedOnBoard := commission.Status == statusCompleted && orderStatusOf(previous) == statusCompleted

		for i := range items {
			for _, old := range previous {
				if old.ID == items[i].ID {
					items[i].PainterUsername = old.PainterUsername
				}
			}
		}

		if err := tx.ReplaceItems(id, items); err != nil {
			return err
		}

		if req.PhotoUrls != nil {
			if err := tx.ReplacePhotos(id, buildPhotos(req.PhotoUrls)); err != nil {
				return err
			}
		}

		if err := refreshUsages(tx, id, username); err != nil {
			return err
		}

		if usesMaterials(commission.Status) {
			if err := refreshWood(tx, id, previous, username); err != nil {
				return err
			}
		}

		// Ikon atau pilihan baru menambah kartu yang belum dikerjakan.
		if finishedOnBoard {
			current, err := tx.FindItems(id)
			if err != nil {
				return err
			}
			if commission.Status = orderStatusOf(current); commission.Status != statusCompleted {
				if err := tx.SaveHeader(commission); err != nil {
					return err
				}
			}
		}

		return tx.SyncStock(id, usesMaterials(commission.Status), username)
	})
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(id)
}

// UpdateStatus dipakai admin. Mulai mengerjakan adalah bagian pelukis, lewat
// StartOrder.
func (u *commissionUsecase) UpdateStatus(id uint, req dto.CommissionStatusRequest, username string) (*entity.Commission, error) {
	return u.changeStatus(id, req, username, func(_ repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status == statusPending && req.Status == statusInProgress {
			return errors.New("pesanan dimulai oleh pelukis dari papan kerjanya")
		}
		return nil
	})
}

// changeStatus menjalankan check setelah pesanannya dikunci.
func (u *commissionUsecase) changeStatus(
	id uint,
	req dto.CommissionStatusRequest,
	username string,
	check func(tx repository.CommissionTx, commission *entity.Commission) error,
) (*entity.Commission, error) {
	err := u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		previous := commission.Status
		if previous == req.Status {
			return nil
		}

		if err := check(tx, commission); err != nil {
			return err
		}
		if !slices.Contains(allowedTransitions[previous], req.Status) {
			return fmt.Errorf("status tidak bisa diubah dari %s ke %s", previous, req.Status)
		}

		commission.Status = req.Status
		commission.UpdatedUsername = username

		commission.ShippedAt = nil
		if req.Status == statusDelivered {
			now := time.Now()
			commission.ShippedAt = &now
		}

		if err := tx.SaveHeader(commission); err != nil {
			return err
		}

		// Kartu Dikirim dibuka lagi supaya pesanannya muncul di papan kerja.
		if previous == statusDelivered {
			if err := tx.ReopenShipping(id, stepShipped); err != nil {
				return err
			}
		}

		// Bahan yang sudah terlanjur terpakai tetap tercatat keluar.
		if req.Status == statusCancelled && req.ReturnMaterials != nil && !*req.ReturnMaterials {
			return nil
		}

		if previous == statusPending && req.Status == statusInProgress {
			if err := tx.LinkMaterialsToStock(id); err != nil {
				return err
			}
			items, err := tx.FindItems(id)
			if err != nil {
				return err
			}
			if err := useWood(tx, items, username); err != nil {
				return err
			}
		}

		// Papannya dipilih lagi saat pesanan dimulai ulang.
		if req.Status == statusPending {
			items, err := tx.FindItems(id)
			if err != nil {
				return err
			}
			if err := releaseWood(tx, items); err != nil {
				return err
			}
		}

		return tx.SyncStock(id, usesMaterials(req.Status), username)
	})
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(id)
}

func (u *commissionUsecase) Delete(id uint) error {
	return u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if len(commission.Payments) > 0 {
			return ErrHasPayments
		}

		if usesMaterials(commission.Status) {
			return ErrInProduction
		}

		return tx.Delete(id)
	})
}

func (u *commissionUsecase) GetProgress(id uint) ([]entity.CommissionProgress, error) {
	return u.repo.FindProgress(id)
}

func (u *commissionUsecase) AddProgress(
	id uint,
	req dto.CommissionProgressRequest,
	username string,
	asPainter bool,
) (*entity.CommissionProgress, error) {
	if !isProgressStage(req.Stage) {
		return nil, errors.New("tahap pengerjaan tidak dikenal")
	}
	if req.ItemID != nil {
		item, err := u.repo.FindItem(*req.ItemID)
		if err != nil {
			return nil, err
		}
		if item.CommissionID != id {
			return nil, gorm.ErrRecordNotFound
		}
		if asPainter && !canPaint(*item, username) {
			return nil, errOtherPainter
		}
	}

	progress := &entity.CommissionProgress{
		CommissionID:     id,
		CommissionItemID: req.ItemID,
		Stage:            req.Stage,
		FileURL:          req.FileURL,
		Note:             req.Note,
		CreatedUsername:  username,
	}

	err := u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status != statusInProgress {
			return errors.New("foto progres hanya bisa ditambah saat pesanan sedang dikerjakan")
		}
		return tx.CreateProgress(progress)
	})
	if err != nil {
		return nil, err
	}

	return progress, nil
}

func (u *commissionUsecase) DeleteProgress(id, progressID uint) error {
	return u.repo.Mutate(id, func(tx repository.CommissionTx, _ *entity.Commission) error {
		return tx.DeleteProgress(id, progressID)
	})
}

// paymentDate memakai jam sekarang untuk pembayaran hari ini, dan tengah hari
// untuk tanggal lampau supaya tanggalnya tidak bergeser karena zona waktu.
func paymentDate(value string, now time.Time) (time.Time, error) {
	if value == "" || value == now.Format(time.DateOnly) {
		return now, nil
	}

	date, err := time.ParseInLocation(time.DateOnly, value, now.Location())
	if err != nil {
		return time.Time{}, errors.New("tanggal bayar tidak valid")
	}
	if date.After(now) {
		return time.Time{}, errors.New("tanggal bayar tidak boleh di masa depan")
	}

	return date.Add(12 * time.Hour), nil
}

// DeletePayment menghapus pembayaran yang salah catat dan menghitung ulang
// status lunasnya.
func (u *commissionUsecase) DeletePayment(commissionID, paymentID uint, username string) (*entity.Commission, error) {
	err := u.repo.Mutate(commissionID, func(tx repository.CommissionTx, commission *entity.Commission) error {
		index := slices.IndexFunc(commission.Payments, func(p entity.CommissionPayment) bool {
			return p.ID == paymentID
		})
		if index < 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.DeletePayment(paymentID); err != nil {
			return err
		}

		paid := sumPayments(slices.Delete(commission.Payments, index, index+1))
		commission.PaymentStatus = paymentStatus(commission.TotalPrice, paid)
		commission.UpdatedUsername = username

		return tx.SaveHeader(commission)
	})
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(commissionID)
}
