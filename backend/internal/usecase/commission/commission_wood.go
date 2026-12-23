package commission

import (
	"slices"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	product "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

// Papan kayu keluar saat pesanan dimulai, dan ditampilkan di kartu Persiapan
// Media.
const stepWood = stepPrepare

// fitsBoard: bahannya sama dan ukurannya sama, boleh dalam posisi terputar.
func fitsBoard(item entity.CommissionItem, p product.MasterProduct) bool {
	if p.MaterialID == nil || *p.MaterialID != item.MaterialID {
		return false
	}
	length, width, err := dimensionsOf(item)
	if err != nil {
		return false
	}
	return (length == p.BoardLength && width == p.BoardWidth) ||
		(length == p.BoardWidth && width == p.BoardLength)
}

// useWood mencatat satu papan untuk tiap ikon. Ikon yang papannya belum
// didaftarkan di Product dilewati supaya pesanannya tetap bisa dikerjakan.
func useWood(tx repository.CommissionTx, items []entity.CommissionItem, username string) error {
	boards, err := tx.FindProductsByRole(product.RoleWood)
	if err != nil {
		return err
	}

	for _, item := range items {
		// Papan pertama yang stoknya cukup. Kalau semuanya habis, papan pertama
		// tetap dicatat supaya SyncStock menolak dengan pesan kekurangannya.
		chosen := -1
		for i, board := range boards {
			if !fitsBoard(item, board.MasterProduct) {
				continue
			}
			if board.Stock >= 1 {
				chosen = i
				break
			}
			if chosen < 0 {
				chosen = i
			}
		}
		if chosen < 0 {
			continue
		}

		board := &boards[chosen]
		board.Stock-- // ikon berikutnya di pesanan ini tidak memakai papan yang sama
		if err := tx.CreateUsage(&entity.CommissionItemUsage{
			CommissionItemID: item.ID,
			Step:             stepWood,
			ProductID:        board.ID,
			ProductName:      board.Name,
			Unit:             board.StockUnit(),
			Quantity:         1,
			CreatedUsername:  username,
		}); err != nil {
			return err
		}
	}
	return nil
}

func releaseWood(tx repository.CommissionTx, items []entity.CommissionItem) error {
	for _, item := range items {
		if err := tx.DeleteUsages(item.ID, stepWood); err != nil {
			return err
		}
	}
	return nil
}

// refreshWood mengganti papan ikon yang baru ditambahkan atau berubah ukuran
// maupun bahannya. Ikon lain dibiarkan, termasuk yang dimulai sebelum papan
// kayu dicatat otomatis.
func refreshWood(
	tx repository.CommissionTx,
	commissionID uint,
	previous []entity.CommissionItem,
	username string,
) error {
	items, err := tx.FindItems(commissionID)
	if err != nil {
		return err
	}
	items = slices.DeleteFunc(items, func(item entity.CommissionItem) bool {
		return slices.ContainsFunc(previous, func(old entity.CommissionItem) bool {
			return old.ID == item.ID && sameWood(old, item)
		})
	})
	if err := releaseWood(tx, items); err != nil {
		return err
	}
	return useWood(tx, items, username)
}

func sameWood(a, b entity.CommissionItem) bool {
	sameSize := (a.SizeID == nil) == (b.SizeID == nil) && (a.SizeID == nil || *a.SizeID == *b.SizeID)
	return sameSize && a.MaterialID == b.MaterialID &&
		a.CustomLength == b.CustomLength && a.CustomWidth == b.CustomWidth
}
