package commission

import (
	"errors"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

// GetPainterOrders berisi pesanan yang sedang dikerjakan, deadline terdekat dulu.
func (u *commissionUsecase) GetPainterOrders() ([]dto.PainterOrderResponse, error) {
	commissions, err := u.repo.FindByStatus(statusInProgress)
	if err != nil {
		return nil, err
	}

	orders := []dto.PainterOrderResponse{}
	for _, commission := range commissions {
		order := dto.PainterOrderResponse{
			ID:         commission.ID,
			ClientName: commission.Client.Name,
			Deadline:   commission.Deadline,
			Notes:      commission.Notes,
			Items:      []dto.PainterItem{},
			PhotoURLs:  []string{},
		}
		for _, item := range commission.Items {
			order.Items = append(order.Items, dto.PainterItem{
				Saint:    item.Saint.Name,
				Size:     item.Size.Size,
				Material: item.Material.Name,
				Style:    item.Style.Name,
				Notes:    item.Notes,

				GoldLeaf:     item.GoldLeaf,
				RaisedBorder: item.RaisedBorder,
			})
		}
		for _, photo := range commission.Photos {
			order.PhotoURLs = append(order.PhotoURLs, photo.FileURL)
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
