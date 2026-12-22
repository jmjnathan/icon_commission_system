package commission

import (
	"errors"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

// GetPainterOrders berisi pesanan di papan kerja, deadline terdekat dulu:
// yang sedang dikerjakan, dan yang selesai dilukis tetapi belum dikirim.
func (u *commissionUsecase) GetPainterOrders() ([]dto.PainterOrderResponse, error) {
	commissions, err := u.repo.FindByStatus(statusInProgress, statusCompleted)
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
