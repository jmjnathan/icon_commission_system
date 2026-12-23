package commission

import (
	"errors"
	"slices"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

// GetPainterOrders berisi pesanan di papan kerja, deadline terdekat dulu:
// yang menunggu dimulai, sedang dikerjakan, dan selesai tetapi belum dikirim.
// painter diisi untuk pelukis: hanya ikon miliknya dan yang belum dibagi.
func (u *commissionUsecase) GetPainterOrders(painter string) ([]dto.PainterOrderResponse, error) {
	commissions, err := u.repo.FindByStatus(statusPending, statusInProgress, statusCompleted)
	if err != nil {
		return nil, err
	}

	orders := []dto.PainterOrderResponse{}
	for _, commission := range commissions {
		// Pesanan yang diselesaikan admin tanpa papan kerja tidak ditampilkan.
		if commission.Status == statusCompleted && orderStatusOf(commission.Items) != statusCompleted {
			continue
		}

		order := dto.PainterOrderResponse{
			ID:         commission.ID,
			ClientName: commission.Client.Name,
			Status:     commission.Status,
			Deadline:   commission.Deadline,
			Notes:      commission.Notes,
			Items:      []dto.PainterItem{},
			PhotoURLs:  []string{},
			Revisions:  []dto.PainterRevision{},

			IsUntouched:    isUntouched(commission.Items),
			WaitingPayment: commission.Status == statusPending && isWaitingPayment(&commission),
		}
		visible := map[uint]bool{}
		for _, item := range commission.Items {
			if painter != "" && !canPaint(item, painter) {
				continue
			}
			visible[item.ID] = true
			order.Items = append(order.Items, dto.PainterItem{
				ID:       item.ID,
				Saint:    item.Saint.Name,
				Size:     item.Size.Size,
				Material: item.Material.Name,
				Style:    item.Style.Name,
				Notes:    item.Notes,

				GoldLeaf:     item.GoldLeaf,
				RaisedBorder: item.RaisedBorder,

				BackCover: item.BackCover,
				Hook:      item.Hook,
				Painter:   item.PainterUsername,
				Steps:     stepsOf(item),
				Usages:    item.Usages,
			})
		}
		if len(order.Items) == 0 {
			continue
		}
		for _, photo := range commission.Photos {
			order.PhotoURLs = append(order.PhotoURLs, photo.FileURL)
		}
		for index, r := range commission.Revisions {
			if !visible[r.CommissionItemID] {
				continue
			}
			order.Revisions = append(order.Revisions, dto.PainterRevision{
				ID:        r.ID,
				Number:    index + 1,
				ItemID:    r.CommissionItemID,
				Comment:   r.Comment,
				NeedsFee:  r.Paid && r.Fee == nil,
				DoneAt:    r.DoneAt,
				CreatedAt: r.CreatedAt,
			})
		}
		orders = append(orders, order)
	}

	return orders, nil
}

// isWaitingPayment: pengerjaan dimulai setelah ada pembayaran, kecuali
// pesanannya gratis.
func isWaitingPayment(commission *entity.Commission) bool {
	return len(commission.Payments) == 0 && commission.TotalPrice > 0
}

// StartOrder dipakai pelukis untuk mulai mengerjakan; bahannya keluar dari
// gudang saat itu juga.
func (u *commissionUsecase) StartOrder(id uint, username string) error {
	req := dto.CommissionStatusRequest{Status: statusInProgress}
	_, err := u.changeStatus(id, req, username, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if _, err := findOwnItems(tx, id, username); err != nil {
			return err
		}
		if commission.Status != statusPending {
			return errors.New("pesanan ini tidak sedang menunggu dimulai")
		}
		if isWaitingPayment(commission) {
			return errors.New("pesanan belum bisa dimulai karena DP-nya belum dicatat admin")
		}
		return nil
	})
	return err
}

// findOwnItems menolak pelukis yang tidak punya ikon di pesanan itu. Hasilnya
// semua ikon pesanan, termasuk milik pelukis lain.
func findOwnItems(tx repository.CommissionTx, id uint, username string) ([]entity.CommissionItem, error) {
	items, err := tx.FindItems(id)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(items, func(i entity.CommissionItem) bool { return canPaint(i, username) }) {
		return nil, errors.New("tidak ada ikon di pesanan ini yang dibagikan ke kamu")
	}
	return items, nil
}

// isUntouched berarti belum ada kartu yang dikerjakan atau bahan yang dicatat,
// selain papan kayu yang keluar sendiri saat pesanan dimulai.
func isUntouched(items []entity.CommissionItem) bool {
	return !slices.ContainsFunc(items, func(item entity.CommissionItem) bool {
		usedMore := slices.ContainsFunc(item.Usages, func(u entity.CommissionItemUsage) bool {
			return u.Step != stepWood
		})
		return usedMore || slices.ContainsFunc(item.Steps, func(s entity.CommissionItemStep) bool {
			return s.Status != stepTodo
		})
	})
}

// CancelStart dipakai pelukis yang salah menekan Mulai Kerjakan: pesanannya
// kembali menunggu dan bahannya kembali ke gudang.
func (u *commissionUsecase) CancelStart(id uint, username string) error {
	req := dto.CommissionStatusRequest{Status: statusPending}
	_, err := u.changeStatus(id, req, username, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status != statusInProgress {
			return errNotInProgress
		}
		items, err := findOwnItems(tx, id, username)
		if err != nil {
			return err
		}
		if !isUntouched(items) {
			return errors.New("sudah ada kartu yang dikerjakan, minta admin untuk membatalkannya")
		}
		return nil
	})
	return err
}

// DeleteOwnProgress dipakai pelukis: hanya foto unggahannya sendiri, dan hanya
// selama pesanan masih dikerjakan.
func (u *commissionUsecase) DeleteOwnProgress(id, progressID uint, username string) error {
	return u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status != statusInProgress {
			return errors.New("foto hanya bisa dihapus saat pesanan sedang dikerjakan")
		}
		return tx.DeleteOwnProgress(id, progressID, username)
	})
}
