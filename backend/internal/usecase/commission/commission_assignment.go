package commission

import (
	"errors"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

var errOtherPainter = errors.New("ikon ini sudah dibagikan ke pelukis lain")

// canPaint: pelukis mengerjakan ikonnya sendiri dan ikon yang belum dibagi.
func canPaint(item entity.CommissionItem, username string) bool {
	return item.PainterUsername == "" || item.PainterUsername == username
}

// takeItem menjadikan ikon yang belum dibagi milik pelukis yang lebih dulu
// mengerjakannya, supaya tidak dikerjakan dua orang.
func takeItem(tx repository.CommissionTx, item *entity.CommissionItem, username string) error {
	if !canPaint(*item, username) {
		return errOtherPainter
	}
	if item.PainterUsername == username {
		return nil
	}
	item.PainterUsername = username
	return tx.SetPainter(item.ID, username)
}

func (u *commissionUsecase) checkPainter(username string) error {
	if username == "" {
		return nil
	}
	ok, err := u.repo.IsPainter(username)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("pelukis " + username + " tidak ditemukan")
	}
	return nil
}

// AssignPainter dipakai admin untuk membagi atau memindahkan ikon. Kartu yang
// sudah dikerjakan tetap tersimpan.
func (u *commissionUsecase) AssignPainter(itemID uint, painter string) error {
	if err := u.checkPainter(painter); err != nil {
		return err
	}
	return u.mutateItem(itemID, func(
		tx repository.CommissionTx,
		commission *entity.Commission,
		_ []entity.CommissionItem,
		item *entity.CommissionItem,
	) error {
		if commission.Status == statusDelivered || commission.Status == statusCancelled {
			return errors.New("pesanan ini sudah selesai atau dibatalkan")
		}
		return tx.SetPainter(item.ID, painter)
	})
}
