package orderrequest

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/orderrequest"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/orderrequest"
	commissionUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/commission"
)

const (
	maxItems = 5
	maxShort = 200
	maxLong  = 2000
)

// NormalizePhone mengembalikan nomor dengan kode negara, atau kosong kalau
// tidak bisa dipakai. Aturannya sama dengan utils/whatsapp.ts di frontend.
func NormalizePhone(phone string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	switch {
	case strings.HasPrefix(digits, "0"):
		digits = "62" + digits[1:]
	case strings.HasPrefix(digits, "8"):
		digits = "62" + digits
	}
	if len(digits) < 10 || len(digits) > 15 {
		return ""
	}
	return digits
}

// Pesannya berbahasa Inggris karena tampil ke pengunjung situs.
func buildRequest(req dto.SubmitRequest, masters *repository.Masters, today time.Time) (*entity.OrderRequest, error) {
	result := &entity.OrderRequest{Status: entity.StatusNew, Photos: []string{}}

	for _, field := range []struct {
		label    string
		value    string
		target   *string
		limit    int
		required bool
	}{
		{"Name", req.Name, &result.Name, maxShort, true},
		{"WhatsApp number", req.Phone, &result.Phone, 30, true},
		{"Email", req.Email, &result.Email, maxShort, false},
		{"City", req.City, &result.City, maxShort, true},
		{"Country", req.Country, &result.Country, maxShort, true},
		{"Address", req.Address, &result.Address, maxLong, false},
		{"Notes", req.Notes, &result.Notes, maxLong, false},
	} {
		value, err := cleanText(field.label, field.value, field.limit, field.required)
		if err != nil {
			return nil, err
		}
		*field.target = value
	}

	if NormalizePhone(result.Phone) == "" {
		return nil, errors.New("please enter a valid WhatsApp number")
	}
	if result.Email != "" {
		if address, err := mail.ParseAddress(result.Email); err != nil || address.Address != result.Email {
			return nil, errors.New("please enter a valid email address")
		}
	}

	if req.Deadline != "" {
		deadline, err := time.Parse("2006-01-02", req.Deadline)
		if err != nil {
			return nil, errors.New("the date is not valid")
		}
		if req.Deadline < today.Format("2006-01-02") {
			return nil, errors.New("the date cannot be in the past")
		}
		result.Deadline = &deadline
	}

	if len(req.Items) == 0 || len(req.Items) > maxItems {
		return nil, fmt.Errorf("please request 1 to %d icons", maxItems)
	}
	for i, item := range req.Items {
		if err := fillItem(&item, masters); err != nil {
			return nil, fmt.Errorf("icon %d: %w", i+1, err)
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

func cleanText(label, value string, limit int, required bool) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\x00", ""))
	if required && value == "" {
		return "", fmt.Errorf("%s is required", label)
	}
	if utf8.RuneCountInString(value) > limit {
		return "", fmt.Errorf("%s is too long (max %d characters)", label, limit)
	}
	return value, nil
}

// tidySpaces membuang spasi di ujung dan spasi berulang.
func tidySpaces(name string) string {
	return strings.Join(strings.Fields(name), " ")
}

func findSaint(saints []master.MasterSaints, name string) *master.MasterSaints {
	for i := range saints {
		if strings.EqualFold(tidySpaces(saints[i].Name), tidySpaces(name)) {
			return &saints[i]
		}
	}
	return nil
}

func saintName(raw string) (string, error) {
	name := tidySpaces(strings.ReplaceAll(raw, "\x00", ""))
	if name == "" {
		return "", errors.New("nama tokoh wajib diisi")
	}
	if utf8.RuneCountInString(name) > maxShort {
		return "", fmt.Errorf("nama tokoh maksimal %d karakter", maxShort)
	}
	return name, nil
}

// fillItem mengisi nama dari data master; nama kiriman pengunjung diabaikan.
func fillItem(item *entity.Item, masters *repository.Masters) error {
	var err error
	if item.Subject, err = cleanText("Subject", item.Subject, maxShort, true); err != nil {
		return err
	}
	if item.Notes, err = cleanText("Notes", item.Notes, maxLong, false); err != nil {
		return err
	}

	item.SaintID, item.SizeName, item.MaterialName, item.StyleName = nil, "", "", ""
	if saint := findSaint(masters.Saints, item.Subject); saint != nil {
		item.SaintID = &saint.ID
		item.Subject = saint.Name
	}

	if item.SizeID != nil {
		item.CustomLength, item.CustomWidth = 0, 0
		for _, size := range masters.Sizes {
			if size.ID == *item.SizeID {
				item.SizeName = fmt.Sprintf("%s (%s)", size.Name, size.Size)
				item.GoldLeaf = item.GoldLeaf && size.GoldLeafPrice != nil
				item.RaisedBorder = item.RaisedBorder && size.RaisedBorderPrice != nil
				if item.BackCover == "motif" && size.BackMotifPrice == nil {
					item.BackCover = ""
				}
			}
		}
		if item.SizeName == "" {
			return errors.New("this size is no longer available, please choose another")
		}
	} else if item.CustomLength != 0 || item.CustomWidth != 0 {
		if commissionUsecase.ValidateCustomSize(item.CustomLength, item.CustomWidth) != nil {
			return errors.New("a custom size must be larger than 10x12 cm and at most 300 cm per side")
		}
	}

	if item.MaterialID != nil {
		for _, material := range masters.Materials {
			if material.ID == *item.MaterialID {
				item.MaterialName = material.Name
			}
		}
		if item.MaterialName == "" {
			return errors.New("this material is no longer available, please choose another")
		}
	}
	if item.StyleID != nil {
		for _, style := range masters.Styles {
			if style.ID == *item.StyleID {
				item.StyleName = style.Name
			}
		}
		if item.StyleName == "" {
			return errors.New("this style is no longer available, please choose another")
		}
	}

	switch item.BackCover {
	case "", "flannel", "plain", "motif":
		return nil
	}
	return errors.New("the back finish is not valid")
}
