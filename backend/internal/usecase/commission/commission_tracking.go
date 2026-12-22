package commission

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/commission"
)

var trackingNumberPattern = regexp.MustCompile(`^[A-Za-z0-9-]{5,40}$`)

func (u *commissionUsecase) UpdateShipping(
	id uint,
	req dto.CommissionShippingRequest,
	username string,
) (*entity.Commission, error) {
	// Resi sering disalin dengan spasi di tengahnya.
	trackingNumber := strings.ToUpper(strings.Join(strings.Fields(req.TrackingNumber), ""))
	if trackingNumber != "" && !trackingNumberPattern.MatchString(trackingNumber) {
		return nil, errors.New("nomor resi hanya boleh huruf, angka, dan tanda hubung (5-40 karakter)")
	}

	err := u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.Status != statusCompleted && commission.Status != statusDelivered {
			return errors.New("resi hanya bisa diisi setelah pesanan selesai dikerjakan")
		}

		commission.Courier = strings.TrimSpace(req.Courier)
		commission.TrackingNumber = trackingNumber
		commission.UpdatedUsername = username
		return tx.SaveHeader(commission)
	})
	if err != nil {
		return nil, err
	}

	return u.repo.FindByID(id)
}

// Share membuat link pantau, atau mengembalikan yang sudah ada.
func (u *commissionUsecase) Share(id uint) (string, error) {
	var token string

	err := u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		if commission.ShareToken != nil {
			token = *commission.ShareToken
			return nil
		}

		random := make([]byte, 16)
		if _, err := rand.Read(random); err != nil {
			return err
		}

		token = hex.EncodeToString(random)
		commission.ShareToken = &token
		return tx.SaveHeader(commission)
	})

	return token, err
}

func (u *commissionUsecase) Unshare(id uint) error {
	return u.repo.Mutate(id, func(tx repository.CommissionTx, commission *entity.Commission) error {
		commission.ShareToken = nil
		return tx.SaveHeader(commission)
	})
}

func (u *commissionUsecase) GetPublicTracking(token string) (*dto.PublicTrackingResponse, error) {
	commission, err := u.repo.FindByShareToken(token)
	if err != nil {
		return nil, err
	}

	progress, err := u.repo.FindProgress(commission.ID)
	if err != nil {
		return nil, err
	}

	response := &dto.PublicTrackingResponse{
		ID:             commission.ID,
		ClientName:     commission.Client.Name,
		Status:         commission.Status,
		OrderDate:      commission.OrderDate,
		Deadline:       commission.Deadline,
		Items:          []dto.PublicTrackingItem{},
		Progress:       []dto.PublicTrackingProgress{},
		Revisions:      []dto.PublicTrackingRevision{},
		FreeRevisions:  freeRevisions,
		Courier:        commission.Courier,
		TrackingNumber: commission.TrackingNumber,
		ShippedAt:      commission.ShippedAt,
	}

	for _, item := range commission.Items {
		steps := []dto.PublicTrackingStep{}
		for _, step := range stepsOf(item) {
			steps = append(steps, dto.PublicTrackingStep{Step: step.Step, Status: step.Status})
		}
		response.Items = append(response.Items, dto.PublicTrackingItem{
			ID:    item.ID,
			Saint: item.Saint.Name,
			Size:  item.Size.Size,
			Style: item.Style.Name,
			Steps: steps,
			CanRevise: acceptsRevision(commission.Status, item) &&
				!hasOpenRevision(commission.Revisions, item.ID),
		})
	}

	for _, r := range commission.Revisions {
		response.Revisions = append(response.Revisions, dto.PublicTrackingRevision{
			ItemID:    r.CommissionItemID,
			Comment:   r.Comment,
			Paid:      r.Paid,
			Fee:       r.Fee,
			Done:      r.DoneAt != nil,
			CreatedAt: r.CreatedAt,
		})
	}

	for _, p := range progress {
		response.Progress = append(response.Progress, dto.PublicTrackingProgress{
			ID:        p.ID,
			Stage:     p.Stage,
			FileURL:   p.FileURL,
			Note:      p.Note,
			CreatedAt: p.CreatedAt,
		})
	}

	return response, nil
}
