package commission

import (
	"testing"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
)

func TestValidateCustomSize(t *testing.T) {
	tests := []struct {
		length, width float64
		valid         bool
	}{
		{0, 20, false},
		{10, -5, false},
		{10, 12, false},
		{12, 10, false},
		{10, 12.5, true},
		{300, 300, true},
		{301, 20, false},
	}
	for _, tt := range tests {
		if err := ValidateCustomSize(tt.length, tt.width); (err == nil) != tt.valid {
			t.Errorf("%vx%v: %v", tt.length, tt.width, err)
		}
	}
}

func TestValidateAddOns(t *testing.T) {
	gold := 10000.0
	small := &master.MasterSize{Name: "Small", GoldLeafPrice: &gold}

	if err := validateAddOns(small, dto.CommissionItemRequest{GoldLeaf: true}); err != nil {
		t.Error(err)
	}
	if validateAddOns(small, dto.CommissionItemRequest{RaisedBorder: true}) == nil {
		t.Error("raised border di Small seharusnya ditolak")
	}
}
