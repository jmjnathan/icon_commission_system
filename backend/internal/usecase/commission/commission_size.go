package commission

import (
	"errors"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
)

// Ukuran custom hanya untuk media di atas Small (10x12 cm).
const (
	customMinArea = 10 * 12
	customMaxSide = 300
)

func validateCustomSize(length, width float64) error {
	if length <= 0 || width <= 0 {
		return errors.New("panjang dan lebar ukuran custom wajib diisi")
	}
	if length > customMaxSide || width > customMaxSide {
		return errors.New("ukuran custom paling besar 300 cm per sisi")
	}
	if length*width <= customMinArea {
		return errors.New("ukuran custom harus lebih besar dari Small (10x12 cm)")
	}
	return nil
}

func validateAddOns(size *master.MasterSize, item dto.CommissionItemRequest) error {
	if item.GoldLeaf && size.GoldLeafPrice == nil {
		return errors.New("gold leaf tidak tersedia untuk ukuran " + size.Name)
	}
	if item.RaisedBorder && size.RaisedBorderPrice == nil {
		return errors.New("raised border tidak tersedia untuk ukuran " + size.Name)
	}
	if item.BackCover == backCoverMotif && size.BackMotifPrice == nil {
		return errors.New("motif belakang tidak tersedia untuk ukuran " + size.Name)
	}
	return nil
}

// checkSize memastikan item memakai ukuran dari master atau ukuran custom.
func (u *commissionUsecase) checkSize(item dto.CommissionItemRequest) error {
	if item.SizeID == nil {
		return validateCustomSize(item.CustomLength, item.CustomWidth)
	}

	size, err := u.sizeRepo.FindByID(*item.SizeID)
	if err != nil {
		return errors.New("ukuran tidak ditemukan")
	}
	return validateAddOns(size, item)
}
