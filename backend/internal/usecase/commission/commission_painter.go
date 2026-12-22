package commission

import (
	"errors"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

// GetPainterOrders berisi pesanan di papan kerja, deadline terdekat dulu:
// yang menunggu dimulai, sedang dikerjakan, dan selesai tetapi belum dikirim.
func (u *commissionUsecase) GetPainterOrders() ([]dto.PainterOrderResponse, error) {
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

			WaitingPayment: commission.Status == statusPending && isWaitingPayment(&commission),
		}
		for _, item := range commission.Items {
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
				Steps:     stepsOf(item),
				Usages:    item.Usages,
			})
		}
		for _, photo := range commission.Photos {
			order.PhotoURLs = append(order.PhotoURLs, photo.FileURL)
		}
		for index, r := range commission.Revisions {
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
	_, err := u.changeStatus(id, req, username, func(commission *entity.Commission) error {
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
