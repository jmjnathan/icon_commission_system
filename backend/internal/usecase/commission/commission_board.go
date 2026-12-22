package commission

import (
	"errors"
	"slices"
	"strings"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	product "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
	"gorm.io/gorm"
)

const freeRevisions = 2

// approvedByClient dicatat sebagai pengubah kartu yang diselesaikan client
// sendiri. Frontend memakainya untuk menandai kartu itu.
const approvedByClient = "Client (link)"

var errNotInProgress = errors.New("pesanan ini sedang tidak dikerjakan")

// mutateItem mengunci pesanan sebuah ikon dan memuat isi papan kerjanya.
func (u *commissionUsecase) mutateItem(
	itemID uint,
	fn func(tx repository.CommissionTx, commission *entity.Commission, items []entity.CommissionItem, item *entity.CommissionItem) error,
) error {
	found, err := u.repo.FindItem(itemID)
	if err != nil {
		return err
	}

	return u.repo.Mutate(found.CommissionID, func(tx repository.CommissionTx, commission *entity.Commission) error {
		items, err := tx.FindItems(commission.ID)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(items, func(i entity.CommissionItem) bool { return i.ID == itemID })
		if index < 0 {
			return gorm.ErrRecordNotFound
		}
		return fn(tx, commission, items, &items[index])
	})
}

// MoveStep menggeser kartu. Status pesanan dan stok gudang ikut disesuaikan.
func (u *commissionUsecase) MoveStep(itemID uint, step, status, username string) error {
	return u.mutateItem(itemID, func(
		tx repository.CommissionTx,
		commission *entity.Commission,
		items []entity.CommissionItem,
		item *entity.CommissionItem,
	) error {
		if err := takeItem(tx, item, username); err != nil {
			return err
		}
		return moveStep(tx, commission, items, item, step, status, username)
	})
}

func moveStep(
	tx repository.CommissionTx,
	commission *entity.Commission,
	items []entity.CommissionItem,
	item *entity.CommissionItem,
	step, status, username string,
) error {
	if commission.Status != statusInProgress && commission.Status != statusCompleted {
		return errNotInProgress
	}
	if !hasStep(*item, step) {
		return errors.New("tahap ini tidak ada di ikon tersebut")
	}

	previous := statusOfStep(*item, step)
	if previous == status {
		return nil
	}
	if err := checkMove(tx, commission.ID, *item, step, status); err != nil {
		return err
	}

	if usesStock(*item, step) {
		if status == stepTodo {
			if err := tx.DeleteUsages(item.ID, step); err != nil {
				return err
			}
		} else if previous == stepTodo {
			if err := useStock(tx, *item, step, username); err != nil {
				return err
			}
		}
	}

	if err := tx.SaveStep(item.ID, step, status, username); err != nil {
		return err
	}

	item.Steps = slices.DeleteFunc(item.Steps, func(s entity.CommissionItemStep) bool { return s.Step == step })
	item.Steps = append(item.Steps, entity.CommissionItemStep{Step: step, Status: status})

	commission.Status = orderStatusOf(items)
	commission.UpdatedUsername = username
	if commission.Status == statusDelivered {
		now := time.Now()
		commission.ShippedAt = &now
	}
	if err := tx.SaveHeader(commission); err != nil {
		return err
	}

	return tx.SyncStock(commission.ID, true, username)
}

func checkMove(tx repository.CommissionTx, commissionID uint, item entity.CommissionItem, step, status string) error {
	if step == stepShipped {
		if status == stepDone && !isPainted(item) {
			return errors.New("selesaikan dulu semua tahap lain sebelum menandai dikirim")
		}
		return nil
	}
	if statusOfStep(item, stepShipped) == stepDone {
		return errors.New("ikon ini sudah ditandai dikirim, kembalikan dulu kartu Dikirim")
	}
	if status != stepDone {
		return nil
	}

	if step == stepGoldLeaf && !slices.ContainsFunc(item.Usages, func(usage entity.CommissionItemUsage) bool {
		return usage.Step == stepGoldLeaf
	}) {
		return errors.New("isi dulu jumlah lembar gold leaf yang dipakai")
	}

	if step == stepRevision {
		revisions, err := tx.FindRevisions(commissionID)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(revisions, func(r entity.CommissionRevision) bool {
			return r.CommissionItemID == item.ID && r.DoneAt == nil
		}) {
			return errors.New("masih ada permintaan revisi yang belum selesai")
		}
	}
	return nil
}

// useStock mencatat barang yang otomatis keluar untuk sebuah tahap.
func useStock(tx repository.CommissionTx, item entity.CommissionItem, step, username string) error {
	goods, err := tx.FindProductsByRole(stockRoles[step])
	if err != nil {
		return err
	}
	if len(goods) == 0 {
		return errors.New("belum ada barang " + product.RoleLabels[stockRoles[step]] + " di Master Data > Product")
	}

	// Pakai barang pertama yang stoknya cukup. Kalau tidak ada, barang pertama
	// tetap dicatat supaya SyncStock menolak dengan pesan kekurangannya.
	var chosen *entity.CommissionItemUsage
	for _, g := range goods {
		quantity, err := stockNeeded(item, step, g.FabricWidth)
		if err != nil {
			return err
		}
		if chosen == nil || g.Stock >= quantity {
			chosen = &entity.CommissionItemUsage{
				CommissionItemID: item.ID,
				Step:             step,
				ProductID:        g.ID,
				ProductName:      g.Name,
				Unit:             g.StockUnit(),
				Quantity:         quantity,
				CreatedUsername:  username,
			}
		}
		if g.Stock >= quantity {
			break
		}
	}
	return tx.CreateUsage(chosen)
}

// refreshUsages menghitung ulang pemakaian barang setelah ukuran atau pilihan
// sebuah ikon diedit.
func refreshUsages(tx repository.CommissionTx, commissionID uint, username string) error {
	items, err := tx.FindItems(commissionID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if !item.GoldLeaf {
			if err := tx.DeleteUsages(item.ID, stepGoldLeaf); err != nil {
				return err
			}
		}

		for step := range stockRoles {
			index := slices.IndexFunc(item.Usages, func(usage entity.CommissionItemUsage) bool { return usage.Step == step })
			wanted := usesStock(item, step) && statusOfStep(item, step) != stepTodo

			switch {
			case !wanted:
				if err := tx.DeleteUsages(item.ID, step); err != nil {
					return err
				}
			case index < 0:
				if err := useStock(tx, item, step, username); err != nil {
					return err
				}
			default:
				usage := item.Usages[index]
				goods, err := tx.FindProduct(usage.ProductID)
				if err != nil {
					return err
				}
				if goods.StockRole != stockRoles[step] {
					continue // kegunaan barangnya sudah diganti, catatan lama dibiarkan
				}
				if usage.Quantity, err = stockNeeded(item, step, goods.FabricWidth); err != nil {
					return err
				}
				if err := tx.SaveUsage(&usage); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (u *commissionUsecase) AddGoldLeaf(itemID uint, req dto.GoldLeafRequest, username string) error {
	return u.mutateItem(itemID, func(
		tx repository.CommissionTx,
		commission *entity.Commission,
		_ []entity.CommissionItem,
		item *entity.CommissionItem,
	) error {
		if commission.Status != statusInProgress {
			return errNotInProgress
		}
		if err := takeItem(tx, item, username); err != nil {
			return err
		}
		if !item.GoldLeaf {
			return errors.New("ikon ini tidak memakai gold leaf")
		}

		goods, err := tx.FindProduct(req.ProductID)
		if err != nil {
			return err
		}
		if goods.StockRole != product.RoleGoldLeaf || !goods.IsActive {
			return errors.New("barang yang dipilih bukan gold leaf")
		}

		if err := tx.CreateUsage(&entity.CommissionItemUsage{
			CommissionItemID: item.ID,
			Step:             stepGoldLeaf,
			ProductID:        goods.ID,
			ProductName:      goods.Name,
			Unit:             goods.StockUnit(),
			Quantity:         req.Sheets,
			CreatedUsername:  username,
		}); err != nil {
			return err
		}
		return tx.SyncStock(commission.ID, true, username)
	})
}

// DeleteGoldLeaf mengembalikan lembaran yang salah catat ke gudang. Pelukis
// hanya bisa menghapus catatannya sendiri.
func (u *commissionUsecase) DeleteGoldLeaf(itemID, usageID uint, username string) error {
	return u.mutateItem(itemID, func(
		tx repository.CommissionTx,
		commission *entity.Commission,
		_ []entity.CommissionItem,
		item *entity.CommissionItem,
	) error {
		if commission.Status != statusInProgress {
			return errNotInProgress
		}
		if !canPaint(*item, username) {
			return errOtherPainter
		}
		if statusOfStep(*item, stepGoldLeaf) == stepDone {
			return errors.New("kartu Gold Leaf sudah selesai, geser dulu ke In Progress")
		}

		if !slices.ContainsFunc(item.Usages, func(usage entity.CommissionItemUsage) bool {
			return usage.ID == usageID && usage.Step == stepGoldLeaf &&
				usage.CreatedUsername == username
		}) {
			return gorm.ErrRecordNotFound
		}

		if err := tx.DeleteUsage(usageID); err != nil {
			return err
		}
		return tx.SyncStock(commission.ID, true, username)
	})
}

// RequestRevision dipanggil client lewat link, selama kartu Koreksi & Revisi
// ikonnya ada di In Progress.
func (u *commissionUsecase) RequestRevision(token string, req dto.RevisionRequest) error {
	comment := strings.TrimSpace(req.Comment)
	if comment == "" {
		return errors.New("tulis dulu apa yang perlu direvisi")
	}

	shared, err := u.repo.FindByShareToken(token)
	if err != nil {
		return err
	}

	return u.repo.Mutate(shared.ID, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.ShareToken == nil || *commission.ShareToken != token {
			return gorm.ErrRecordNotFound
		}

		items, err := tx.FindItems(commission.ID)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(items, func(i entity.CommissionItem) bool { return i.ID == req.ItemID })
		if index < 0 {
			return gorm.ErrRecordNotFound
		}
		if !acceptsRevision(commission.Status, items[index]) {
			return errors.New("ikon ini sedang tidak menerima revisi")
		}

		revisions, err := tx.FindRevisions(commission.ID)
		if err != nil {
			return err
		}
		if hasOpenRevision(revisions, req.ItemID) {
			return errors.New("revisi sebelumnya masih dikerjakan")
		}

		paid := len(revisions) >= freeRevisions
		if paid && !req.AcceptPaid {
			return errors.New("jatah revisi gratis sudah habis, revisi berikutnya dikenakan biaya")
		}

		return tx.SaveRevision(&entity.CommissionRevision{
			CommissionID:     commission.ID,
			CommissionItemID: req.ItemID,
			Comment:          comment,
			Paid:             paid,
		})
	})
}

// ApproveItem dipanggil client lewat link kalau ikonnya sudah cocok. Kartu
// Koreksi & Revisi ikon itu langsung selesai.
func (u *commissionUsecase) ApproveItem(token string, itemID uint) error {
	return u.mutateItem(itemID, func(
		tx repository.CommissionTx,
		commission *entity.Commission,
		items []entity.CommissionItem,
		item *entity.CommissionItem,
	) error {
		if commission.ShareToken == nil || *commission.ShareToken != token {
			return gorm.ErrRecordNotFound
		}
		if !acceptsRevision(commission.Status, *item) {
			return errors.New("ikon ini sedang tidak menunggu persetujuan")
		}
		return moveStep(tx, commission, items, item, stepRevision, stepDone, approvedByClient)
	})
}

func acceptsRevision(orderStatus string, item entity.CommissionItem) bool {
	return orderStatus == statusInProgress && statusOfStep(item, stepRevision) == stepInProgress
}

func hasOpenRevision(revisions []entity.CommissionRevision, itemID uint) bool {
	return slices.ContainsFunc(revisions, func(r entity.CommissionRevision) bool {
		return r.CommissionItemID == itemID && r.DoneAt == nil
	})
}

func (u *commissionUsecase) CompleteRevision(id, revisionID uint, username string) error {
	return u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status != statusInProgress {
			return errNotInProgress
		}
		revision, err := tx.FindRevision(id, revisionID)
		if err != nil {
			return err
		}
		items, err := tx.FindItems(id)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(items, func(i entity.CommissionItem) bool {
			return i.ID == revision.CommissionItemID && !canPaint(i, username)
		}) {
			return errOtherPainter
		}
		if revision.Paid && revision.Fee == nil {
			return errors.New("biaya revisi ini belum ditentukan admin")
		}
		if revision.DoneAt != nil {
			return nil
		}

		now := time.Now()
		revision.DoneAt = &now
		revision.DoneUsername = username
		return tx.SaveRevision(revision)
	})
}

// SetRevisionFee menambahkan biaya revisi ke total tagihan pesanan.
func (u *commissionUsecase) SetRevisionFee(id, revisionID uint, fee float64, username string) (*entity.Commission, error) {
	return u.changeRevision(id, username, func(tx repository.CommissionTx) error {
		revision, err := tx.FindRevision(id, revisionID)
		if err != nil {
			return err
		}
		if !revision.Paid {
			return errors.New("revisi ini masih termasuk jatah gratis")
		}
		revision.Fee = &fee
		return tx.SaveRevision(revision)
	})
}

func (u *commissionUsecase) DeleteRevision(id, revisionID uint, username string) (*entity.Commission, error) {
	return u.changeRevision(id, username, func(tx repository.CommissionTx) error {
		if _, err := tx.FindRevision(id, revisionID); err != nil {
			return err
		}
		return tx.DeleteRevision(revisionID)
	})
}

func (u *commissionUsecase) changeRevision(
	id uint,
	username string,
	fn func(tx repository.CommissionTx) error,
) (*entity.Commission, error) {
	err := u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status == statusCancelled {
			return errors.New("pesanan sudah dibatalkan")
		}
		if err := fn(tx); err != nil {
			return err
		}

		revisions, err := tx.FindRevisions(id)
		if err != nil {
			return err
		}
		commission.RevisionFee = 0
		for _, r := range revisions {
			if r.Fee != nil {
				commission.RevisionFee += *r.Fee
			}
		}

		commission.UpdatedUsername = username
		if err := applyTotal(commission); err != nil {
			return err
		}
		return tx.SaveHeader(commission)
	})
	if err != nil {
		return nil, err
	}
	return u.repo.FindByID(id)
}
